// Package smol runs a small instruction-tuned language model inside a test:
// SmolLM2-135M-Instruct's weights read straight from the Hugging Face
// safetensors file, a greedy forward pass over them in Go, and the ChatML turns
// the model was trained to answer. Nothing here talks to a server, and once the
// weights are on disk nothing needs the network either.
//
// It exists so the chat's tests can hear sentences a real language model wrote
// in proper English, instead of sentences a test author wrote by hand.
package smol

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

// config is the model's shape, from the config.json Hugging Face ships beside
// the weights.
type config struct {
	HiddenSize       int     `json:"hidden_size"`
	IntermediateSize int     `json:"intermediate_size"`
	NumLayers        int     `json:"num_hidden_layers"`
	NumHeads         int     `json:"num_attention_heads"`
	NumKVHeads       int     `json:"num_key_value_heads"`
	VocabSize        int     `json:"vocab_size"`
	MaxPositions     int     `json:"max_position_embeddings"`
	RopeTheta        float64 `json:"rope_theta"`
	RMSNormEps       float64 `json:"rms_norm_eps"`
	EOSTokenID       int     `json:"eos_token_id"`
}

// headDim is how wide one attention head is.
func (c config) headDim() int { return c.HiddenSize / c.NumHeads }

// kvDim is how wide one layer's key or value is: three heads where a
// nine-head query reads them in groups of three.
func (c config) kvDim() int { return c.NumKVHeads * c.headDim() }

// matrix is a weight block as the forward pass multiplies by it: rows outputs,
// cols inputs, row-major.
type matrix struct {
	rows, cols int
	data       []float32
}

// row is the weights of one output.
func (m matrix) row(r int) []float32 { return m.data[r*m.cols : (r+1)*m.cols] }

// layerWeights is one transformer block, as SmolLM2 names it.
type layerWeights struct {
	inputNorm, postNorm []float32
	q, k, v, o          matrix
	gate, up, down      matrix
}

// Model is SmolLM2-135M-Instruct in memory. It is read-only once loaded, so
// several conversations may run over the same weights; each generation keeps
// its own cache of what the tokens before it attended to.
type Model struct {
	cfg    config
	embed  matrix
	layers []layerWeights
	norm   []float32
	// invFreq is the rotary embedding's per-pair frequency, the same for every
	// position and every layer.
	invFreq []float32
}

// Load reads the model directory: config.json names the shape of the network,
// model.safetensors holds its weights.
func Load(dir string) (*Model, error) {
	var cfg config
	raw, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("read config.json: %w", err)
	}
	tensors, err := readSafetensors(filepath.Join(dir, "model.safetensors"))
	if err != nil {
		return nil, err
	}

	m := &Model{cfg: cfg}
	m.embed, err = takeMatrix(tensors, "model.embed_tokens.weight", cfg.VocabSize, cfg.HiddenSize)
	if err != nil {
		return nil, err
	}
	m.norm, err = takeVector(tensors, "model.norm.weight", cfg.HiddenSize)
	if err != nil {
		return nil, err
	}
	for i := range cfg.NumLayers {
		layer, err := takeLayer(tensors, i, cfg)
		if err != nil {
			return nil, err
		}
		m.layers = append(m.layers, layer)
	}
	m.invFreq = rotaryFrequencies(cfg)
	return m, nil
}

// takeLayer reads one block's nine tensors, checked against the shape the
// forward pass will multiply them in.
func takeLayer(tensors map[string]tensor, i int, cfg config) (layerWeights, error) {
	prefix := fmt.Sprintf("model.layers.%d.", i)
	var w layerWeights
	var err error
	if w.inputNorm, err = takeVector(tensors, prefix+"input_layernorm.weight", cfg.HiddenSize); err != nil {
		return w, err
	}
	if w.postNorm, err = takeVector(tensors, prefix+"post_attention_layernorm.weight", cfg.HiddenSize); err != nil {
		return w, err
	}
	if w.q, err = takeMatrix(tensors, prefix+"self_attn.q_proj.weight", cfg.HiddenSize, cfg.HiddenSize); err != nil {
		return w, err
	}
	if w.k, err = takeMatrix(tensors, prefix+"self_attn.k_proj.weight", cfg.kvDim(), cfg.HiddenSize); err != nil {
		return w, err
	}
	if w.v, err = takeMatrix(tensors, prefix+"self_attn.v_proj.weight", cfg.kvDim(), cfg.HiddenSize); err != nil {
		return w, err
	}
	if w.o, err = takeMatrix(tensors, prefix+"self_attn.o_proj.weight", cfg.HiddenSize, cfg.HiddenSize); err != nil {
		return w, err
	}
	if w.gate, err = takeMatrix(tensors, prefix+"mlp.gate_proj.weight", cfg.IntermediateSize, cfg.HiddenSize); err != nil {
		return w, err
	}
	if w.up, err = takeMatrix(tensors, prefix+"mlp.up_proj.weight", cfg.IntermediateSize, cfg.HiddenSize); err != nil {
		return w, err
	}
	w.down, err = takeMatrix(tensors, prefix+"mlp.down_proj.weight", cfg.HiddenSize, cfg.IntermediateSize)
	return w, err
}

// takeVector is one one-dimensional tensor, checked against its expected length.
func takeVector(tensors map[string]tensor, name string, size int) ([]float32, error) {
	t, ok := tensors[name]
	if !ok {
		return nil, fmt.Errorf("the model has no %s", name)
	}
	if len(t.data) != size {
		return nil, fmt.Errorf("%s holds %d values, want %d", name, len(t.data), size)
	}
	return t.data, nil
}

// takeMatrix is one two-dimensional tensor, checked against the shape the
// forward pass multiplies it in: rows outputs, cols inputs.
func takeMatrix(tensors map[string]tensor, name string, rows, cols int) (matrix, error) {
	t, ok := tensors[name]
	if !ok {
		return matrix{}, fmt.Errorf("the model has no %s", name)
	}
	if len(t.shape) != 2 || t.shape[0] != rows || t.shape[1] != cols {
		return matrix{}, fmt.Errorf("%s is shaped %v, want [%d %d]", name, t.shape, rows, cols)
	}
	return matrix{rows: rows, cols: cols, data: t.data}, nil
}

// rotaryFrequencies is the rotary embedding's angle per position for each pair
// of head halves: 1 / theta^(2j/headDim).
func rotaryFrequencies(cfg config) []float32 {
	half := cfg.headDim() / 2
	freqs := make([]float32, half)
	for j := range half {
		freqs[j] = float32(1 / math.Pow(cfg.RopeTheta, float64(2*j)/float64(cfg.headDim())))
	}
	return freqs
}

// Generate continues the prompt greedily - the most likely token each time,
// which is what makes a test repeatable - and stops at <|im_end|> or after
// maxTokens. The prompt is not in the reply.
func (m *Model) Generate(prompt []int, maxTokens int) []int {
	s := m.newSession(len(prompt) + maxTokens)
	var logits []float32
	for _, id := range prompt {
		logits = s.next(id)
	}
	reply := make([]int, 0, maxTokens)
	for range maxTokens {
		id := argmax(logits)
		if id == m.cfg.EOSTokenID {
			break
		}
		reply = append(reply, id)
		logits = s.next(id)
	}
	return reply
}

// session is one generation in progress: the tokens fed so far are kept as
// their keys and values per layer, so each new token attends to them instead of
// the forward pass being rerun over the whole prompt.
type session struct {
	m    *Model
	pos  int
	keys [][][]float32 // [layer][position] of kvDim
	vals [][][]float32
}

func (m *Model) newSession(tokens int) *session {
	s := &session{m: m}
	for range m.layers {
		s.keys = append(s.keys, make([][]float32, 0, tokens))
		s.vals = append(s.vals, make([][]float32, 0, tokens))
	}
	return s
}

// next feeds one token at the next position and returns the score of every
// token in the vocabulary as the one after it.
func (s *session) next(token int) []float32 {
	x := append([]float32(nil), s.m.embed.row(token)...)
	for l := range s.m.layers {
		x = s.block(l, x)
	}
	x = normalise(x, s.m.norm, s.m.cfg.RMSNormEps)
	// The output projection shares its weights with the embedding table.
	logits := matvec(s.m.embed, x)
	s.pos++
	return logits
}

// block runs one transformer layer over x, on the token at the session's
// current position, and returns the vector the next layer reads.
func (s *session) block(l int, x []float32) []float32 {
	w := &s.m.layers[l]
	cfg := s.m.cfg

	h := normalise(x, w.inputNorm, cfg.RMSNormEps)
	q := matvec(w.q, h)
	k := matvec(w.k, h)
	v := matvec(w.v, h)
	s.m.rotary(q, s.pos)
	s.m.rotary(k, s.pos)
	s.keys[l] = append(s.keys[l], k)
	s.vals[l] = append(s.vals[l], v)

	attended := s.attend(l, q)
	add(x, matvec(w.o, attended))

	h = normalise(x, w.postNorm, cfg.RMSNormEps)
	gate := matvec(w.gate, h)
	up := matvec(w.up, h)
	for i := range gate {
		gate[i] = silu(gate[i]) * up[i]
	}
	add(x, matvec(w.down, gate))
	return x
}

// attend is what one token reads from the ones before it: each query head
// looks at every position seen so far through its group's key head.
func (s *session) attend(l int, q []float32) []float32 {
	cfg := s.m.cfg
	headDim := cfg.headDim()
	perGroup := cfg.NumHeads / cfg.NumKVHeads
	keys, vals := s.keys[l], s.vals[l]

	out := make([]float32, 0, cfg.HiddenSize)
	scores := make([]float32, len(keys))
	for head := range cfg.NumHeads {
		query := q[head*headDim : (head+1)*headDim]
		group := (head / perGroup) * headDim
		for pos, key := range keys {
			scores[pos] = dot(query, key[group:group+headDim]) / float32(math.Sqrt(float64(headDim)))
		}
		softmax(scores)
		for d := range headDim {
			var sum float32
			for pos, val := range vals {
				sum += scores[pos] * val[group+d]
			}
			out = append(out, sum)
		}
	}
	return out
}

// rotary turns each head's pairs of halves by the position's angle, the way the
// model's position information is stored.
func (m *Model) rotary(v []float32, pos int) {
	headDim := m.cfg.headDim()
	half := headDim / 2
	for start := 0; start < len(v); start += headDim {
		head := v[start : start+headDim]
		for j := range half {
			angle := float32(pos) * m.invFreq[j]
			sin, cos := float32(math.Sin(float64(angle))), float32(math.Cos(float64(angle)))
			a, b := head[j], head[j+half]
			head[j] = a*cos - b*sin
			head[j+half] = b*cos + a*sin
		}
	}
}

// normalise is the layer norm of this family: every value scaled by the
// reciprocal root-mean-square of the vector, then the layer's own gains.
func normalise(x, gain []float32, eps float64) []float32 {
	var squares float64
	for _, v := range x {
		squares += float64(v) * float64(v)
	}
	scale := float32(1 / math.Sqrt(squares/float64(len(x))+eps))
	out := make([]float32, len(x))
	for i, v := range x {
		out[i] = v * scale * gain[i]
	}
	return out
}

// silu is the gated activation of the feed-forward block.
func silu(v float32) float32 { return v / (1 + float32(math.Exp(float64(-v)))) }

// add is x += delta: a block's output joins the residual stream in place.
func add(x, delta []float32) {
	for i := range x {
		x[i] += delta[i]
	}
}

// softmax turns scores into weights that sum to one, in place.
func softmax(scores []float32) {
	highest := scores[0]
	for _, s := range scores[1:] {
		if s > highest {
			highest = s
		}
	}
	var sum float32
	for i, s := range scores {
		scores[i] = float32(math.Exp(float64(s - highest)))
		sum += scores[i]
	}
	for i := range scores {
		scores[i] /= sum
	}
}

// argmax is the greedily chosen next token: the highest score, the earliest
// one on a tie.
func argmax(scores []float32) int {
	best := 0
	for i := 1; i < len(scores); i++ {
		if scores[i] > scores[best] {
			best = i
		}
	}
	return best
}

// dot is the inner product the matrix multiplies and attention are built from.
func dot(a, b []float32) float32 {
	var sum float32
	for i, v := range a {
		sum += v * b[i]
	}
	return sum
}

// parallelFloor is the matrix size above which the rows are shared out across
// the cores: below it the sharing costs more than it saves.
const parallelFloor = 1 << 18

// matvec is w·x, one row of weights per output. Rows are independent, so a
// large matrix is cut into one band per core.
func matvec(w matrix, x []float32) []float32 {
	out := make([]float32, w.rows)
	if w.rows*w.cols < parallelFloor {
		for r := range w.rows {
			out[r] = dot(w.row(r), x)
		}
		return out
	}
	workers := min(runtime.GOMAXPROCS(0), w.rows)
	var wg sync.WaitGroup
	band := (w.rows + workers - 1) / workers
	for start := 0; start < w.rows; start += band {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for r := start; r < min(start+band, w.rows); r++ {
				out[r] = dot(w.row(r), x)
			}
		}()
	}
	wg.Wait()
	return out
}
