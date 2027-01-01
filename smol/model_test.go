package smol

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// loadModel opens the model these tests need. CI has no weights, so they skip
// unless CHAT_LLM_DIR points at a directory; the first run fetches the model
// into it and every later run reuses what is there.
func loadModel(t *testing.T) (*Model, *Tokenizer) {
	t.Helper()
	dir := os.Getenv("CHAT_LLM_DIR")
	if dir == "" {
		t.Skip("set CHAT_LLM_DIR to a directory to run the local language model tests (the first run fetches the model into it)")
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

// The tone the model is asked for, as a player would put it, and the ids the
// model's own tokenizer makes of it (recorded from Hugging Face's tokenizer for
// the ChatML prompt below).
const toneWish = "I want a crunch tone with a plate reverb and a slapback delay for the Mooer GE200. Describe it in one short English sentence."

var tonePromptIDs = []int{
	1, 9690, 198, 2683, 359, 253, 15987, 363, 30, 20263, 260, 15987, 9238, 346,
	1277, 281, 582, 1890, 6330, 30, 2, 198, 1, 4093, 198, 57, 1277, 253, 27829,
	9238, 351, 253, 6496, 298, 11906, 284, 253, 1509, 512, 2676, 7223, 327, 260,
	372, 568, 259, 22766, 34, 32, 32, 30, 20263, 357, 281, 582, 1890, 2321, 6330,
	30, 2, 198, 1, 520, 9531, 198,
}

var toneWishTurns = []Turn{
	{Role: "system", Content: "You are a guitarist. Describe the guitar tone you want in one short sentence."},
	{Role: "user", Content: toneWish},
}

// TestChatMLMakesTheIdsTheModelWasTrainedOn: the markers are the model's own
// tokens and everything between them is its own tokenizer's ids, so the model
// is asked the way it was trained to be asked.
func TestChatMLMakesTheIdsTheModelWasTrainedOn(t *testing.T) {
	_, tk := loadModel(t)

	ids, err := tk.ChatML(toneWishTurns...)
	if err != nil {
		t.Fatalf("lay the conversation out: %v", err)
	}
	if !slices.Equal(ids, tonePromptIDs) {
		t.Fatalf("the ChatML prompt is not the ids the model was trained on:\n got %v\nwant %v", ids, tonePromptIDs)
	}
}

// TestTheModelAnswersInProperEnglish: the weights read here are the ones Hugging
// Face publishes, and the greedy reply is the one Hugging Face's own model gives
// for the same prompt, token for token. A near miss here means the forward pass
// reads the weights wrong, which is what makes the sentences suspect.
func TestTheModelAnswersInProperEnglish(t *testing.T) {
	model, tk := loadModel(t)
	prompt, err := tk.ChatML(toneWishTurns...)
	if err != nil {
		t.Fatalf("lay the conversation out: %v", err)
	}

	reply := model.Generate(prompt, 40)
	want := []int{
		57, 1277, 253, 27829, 9238, 351, 253, 6496, 298, 11906, 284, 253, 1509, 512,
		2676, 7223, 327, 260, 372, 568, 259, 22766, 34, 32, 32, 30,
	}
	if !slices.Equal(reply, want) {
		t.Fatalf("the model said %q, want %q", tk.Words(reply),
			tk.Words(want))
	}
	if got := tk.Words(reply); got != "I want a crunch tone with a plate reverb and a slapback delay for the Mooer GE200." {
		t.Errorf("the reply reads %q", got)
	}
}
