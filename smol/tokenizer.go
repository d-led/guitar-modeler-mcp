package smol

import (
	"fmt"

	"github.com/sugarme/tokenizer"
	"github.com/sugarme/tokenizer/pretrained"
)

// The ChatML markers SmolLM2-Instruct was trained on: a turn opens with the
// first, names its role, and closes with the second.
const (
	imStart = "<|im_start|>"
	imEnd   = "<|im_end|>"
)

// Turn is one message of a conversation: who said it, and what they said.
type Turn struct {
	Role    string
	Content string
}

// Tokenizer is the model's own tokenizer, read from the tokenizer.json Hugging
// Face ships beside the weights, so a sentence is cut into the ids the model
// was trained on rather than into a near guess at them.
type Tokenizer struct {
	tk      *tokenizer.Tokenizer
	startID int
	endID   int
}

// OpenTokenizer reads a Hugging Face tokenizer.json.
func OpenTokenizer(path string) (*Tokenizer, error) {
	tk, err := pretrained.FromFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	t := &Tokenizer{tk: tk}
	var ok bool
	if t.startID, ok = tk.TokenToId(imStart); !ok {
		return nil, fmt.Errorf("%s has no %s token", path, imStart)
	}
	if t.endID, ok = tk.TokenToId(imEnd); !ok {
		return nil, fmt.Errorf("%s has no %s token", path, imEnd)
	}
	return t, nil
}

// Encode is the ids of a plain sentence.
func (t *Tokenizer) Encode(text string) ([]int, error) {
	enc, err := t.tk.EncodeSingle(text)
	if err != nil {
		return nil, err
	}
	return enc.GetIds(), nil
}

// ChatML lays a conversation out the way the model was trained to read it - a
// turn is <|im_start|>role\ncontent<|im_end|>\n - and opens the assistant's
// turn for the reply. The markers go in as the model's own tokens: they are
// what tells it to answer rather than to continue.
func (t *Tokenizer) ChatML(turns ...Turn) ([]int, error) {
	newline, err := t.Encode("\n")
	if err != nil {
		return nil, err
	}
	ids := make([]int, 0, 64)
	for _, turn := range turns {
		words, err := t.Encode(turn.Role + "\n" + turn.Content)
		if err != nil {
			return nil, err
		}
		ids = append(ids, t.startID)
		ids = append(ids, words...)
		ids = append(ids, t.endID)
		ids = append(ids, newline...)
	}
	opening, err := t.Encode("assistant\n")
	if err != nil {
		return nil, err
	}
	return append(append(ids, t.startID), opening...), nil
}

// Words is the text a reply's ids spell.
func (t *Tokenizer) Words(ids []int) string { return t.tk.Decode(ids, true) }
