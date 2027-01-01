package smol

import (
	"os"
	"path/filepath"
	"testing"
)

// loadModel opens the model the chat test hears. CI has no weights, so the test
// skips unless CHAT_LLM_DIR points at a directory; the first run fetches the
// model into it and every later run reuses what is there.
func loadModel(t *testing.T) (*Model, *Tokenizer) {
	t.Helper()
	dir := os.Getenv("CHAT_LLM_DIR")
	if dir == "" {
		t.Skip("set CHAT_LLM_DIR to a directory to run the local language model test (the first run fetches the model into it)")
	}
	if err := ensureModel(dir); err != nil {
		t.Fatalf("fetch the model into %s: %v", dir, err)
	}
	model, err := Load(dir)
	if err != nil {
		t.Fatalf("load the model: %v", err)
	}
	tk, err := OpenTokenizer(filepath.Join(dir, "tokenizer.json"))
	if err != nil {
		t.Fatalf("open the tokenizer: %v", err)
	}
	return model, tk
}

// say runs one whole ChatML exchange: the model continues the conversation
// greedily and answers in the words a player would read.
func say(t *testing.T, model *Model, tk *Tokenizer, turns ...Turn) string {
	t.Helper()
	prompt, err := tk.ChatML(turns...)
	if err != nil {
		t.Fatalf("lay the conversation out: %v", err)
	}
	reply := model.Generate(prompt, 64)
	if len(reply) == 0 {
		t.Fatal("the model said nothing")
	}
	return tk.Words(reply)
}
