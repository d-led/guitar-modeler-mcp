package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/nlpodyssey/cybertron/pkg/models/bert"
	"github.com/nlpodyssey/cybertron/pkg/tasks"
	"github.com/nlpodyssey/cybertron/pkg/tasks/textencoding"

	"github.com/d-led/guitar-modeler-mcp/internal/chat"
)

// embeddingFloor is the cosine below which an answer is not reported. A phrase
// and a window that says it score near 1, a description that means it sits in the
// 0.7s, and unrelated text stays below 0.6 - "rockabilly" is a slapback, not a
// bass amp.
const embeddingFloor = 0.65

// embedded is one vocabulary phrase with its vector.
type embedded struct {
	slot   chat.Slot
	name   string
	phrase string
	vec    []float64
}

// EmbeddingScorer compares phrases as sentence embeddings from a small
// transformer encoder: the same vocabulary and the same conversation as the light
// binary, but a phrase is understood by meaning rather than by shared letters.
type EmbeddingScorer struct {
	model  textencoding.Interface
	values []chat.Value
	docs   []embedded
}

// NewEmbeddingScorer loads the encoder, converting it once into modelsDir, and
// embeds every vocabulary phrase. The first run downloads the model from
// Hugging Face into that directory; nothing of it is committed.
func NewEmbeddingScorer(values []chat.Value, modelsDir string) (*EmbeddingScorer, error) {
	model, err := LoadEncoder(modelsDir)
	if err != nil {
		return nil, err
	}
	s := &EmbeddingScorer{model: model, values: values}
	ctx := context.Background()
	for _, v := range values {
		for _, phrase := range v.Phrases {
			vec, err := s.encode(ctx, phrase)
			if err != nil {
				return nil, fmt.Errorf("embed %q: %w", phrase, err)
			}
			s.docs = append(s.docs, embedded{slot: v.Slot, name: v.Name, phrase: phrase, vec: vec})
		}
	}
	return s, nil
}

// LoadEncoder puts the encoder on disk and loads it: the first run downloads the
// weights from Hugging Face and converts them, later runs reuse the conversion. It
// is separate from NewEmbeddingScorer so a build script can fetch the model
// without holding a conversation.
func LoadEncoder(modelsDir string) (textencoding.Interface, error) {
	model, err := tasks.LoadModelForTextEncoding(&tasks.Config{
		ModelsDir: modelsDir,
		ModelName: textencoding.DefaultModel, // sentence-transformers/all-MiniLM-L6-v2
	})
	if err != nil {
		return nil, fmt.Errorf("load %s into %s (the first run downloads and converts it): %w",
			textencoding.DefaultModel, modelsDir, err)
	}
	return model, nil
}

// DefaultModelsDir is where the converted encoder lives: the user's cache
// directory, never the repository.
func DefaultModelsDir() string {
	if dir := os.Getenv("GUITAR_MODELER_MODELS"); dir != "" {
		return dir
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return "smarter-models"
	}
	return filepath.Join(cache, "guitar-modeler-mcp", "models")
}

// scored is the closest phrase in one slot.
type scored struct {
	name   string
	phrase string
	score  float64
}

// Score is the embedding's version of the light matcher: every window of the
// sentence is embedded and compared to every phrase, and the closest phrase per
// slot is reported above the floor. A window is what keeps "a slapback" from being
// diluted by the rest of a long sentence.
func (s *EmbeddingScorer) Score(sentence string) []chat.Match {
	best := s.bestPerSlot(sentence, "")
	var out []chat.Match
	for _, slot := range chat.Slots() {
		if match, ok := best[slot]; ok && match.score >= embeddingFloor {
			out = append(out, chat.Match{Slot: slot, Value: match.name, Score: match.score})
		}
	}
	return out
}

// Suggest is the nearest answer in a slot, whatever its score: the "did you mean"
// a person hears after a word the vocabulary does not know.
func (s *EmbeddingScorer) Suggest(sentence string, slot chat.Slot) (string, float64, bool) {
	match, ok := s.bestPerSlot(sentence, slot)[slot]
	if !ok {
		return "", 0, false
	}
	return match.name, match.score, true
}

// bestPerSlot embeds every window and keeps the closest phrase per slot. A slot
// limits the comparison to one answer's phrases.
func (s *EmbeddingScorer) bestPerSlot(sentence string, only chat.Slot) map[chat.Slot]scored {
	best := make(map[chat.Slot]scored)
	ctx := context.Background()
	for _, window := range windows(sentence) {
		vec, err := s.encode(ctx, window)
		if err != nil {
			continue
		}
		for _, doc := range s.docs {
			if only != "" && doc.slot != only {
				continue
			}
			score := dot(vec, doc.vec)
			current := best[doc.slot]
			if betterEmbedding(score, doc.phrase, current.name, current.score) {
				best[doc.slot] = scored{name: doc.name, phrase: doc.phrase, score: score}
			}
		}
	}
	return best
}

// windows are the phrase candidates: the sentence itself and every run of up to
// maxWindowWords words, so a named answer and a described tone are both seen.
func windows(sentence string) []string {
	words := strings.Fields(sentence)
	seen := make(map[string]bool)
	var out []string
	add := func(window string) {
		if !seen[window] {
			seen[window] = true
			out = append(out, window)
		}
	}
	add(sentence)
	for start := range words {
		for length := 1; length <= maxWindowWords && start+length <= len(words); length++ {
			add(strings.Join(words[start:start+length], " "))
		}
	}
	return out
}

// maxWindowWords is how many words one answer may be said in.
const maxWindowWords = 4

// Missed is the light matcher's miss list: which words the vocabulary lacks is
// not a question of how phrases are compared.
func (s *EmbeddingScorer) Missed(sentence string) []string {
	return chat.MissedWords(sentence, s.values)
}

// encode embeds a phrase and normalises the vector, so a dot product is a cosine.
func (s *EmbeddingScorer) encode(ctx context.Context, text string) ([]float64, error) {
	response, err := s.model.Encode(ctx, text, int(bert.MeanPooling))
	if err != nil {
		return nil, err
	}
	vector := response.Vector.Data().F64()
	var sum float64
	for _, value := range vector {
		sum += value * value
	}
	if sum == 0 {
		return nil, errors.New("the encoder returned an empty vector")
	}
	norm := math.Sqrt(sum)
	out := make([]float64, len(vector))
	for i, value := range vector {
		out[i] = value / norm
	}
	return out, nil
}

// dot is the cosine of two normalised vectors.
func dot(a, b []float64) float64 {
	var sum float64
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

// betterEmbedding prefers a higher similarity, and on a tie the phrase said in
// more words ("big hall" over the "hall" its phrase contains).
func betterEmbedding(score float64, phrase, currentName string, currentScore float64) bool {
	if score > currentScore+1e-9 {
		return true
	}
	if math.Abs(score-currentScore) > 1e-9 {
		return false
	}
	return len(strings.Fields(phrase)) > len(strings.Fields(currentName))
}
