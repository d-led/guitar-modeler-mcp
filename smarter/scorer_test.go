package main

import (
	"os"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/chat"
)

// embeddingScorer loads the encoder for the tests that need it. CI has no model,
// so the tests skip unless SMARTER_MODEL_DIR points at a models directory the
// binary has already filled.
func embeddingScorer(t *testing.T) *EmbeddingScorer {
	t.Helper()
	dir := os.Getenv("SMARTER_MODEL_DIR")
	if dir == "" {
		t.Skip("set SMARTER_MODEL_DIR to a filled models directory to run the embedding tests")
	}
	scorer, err := NewEmbeddingScorer(chat.Values(), dir)
	if err != nil {
		t.Fatalf("load the encoder: %v", err)
	}
	return scorer
}

// TestASentenceNamesItsAnswersByMeaning: the embedding matcher is the one that
// understands a sentence the vocabulary was not seeded with.
func TestASentenceNamesItsAnswersByMeaning(t *testing.T) {
	scorer := embeddingScorer(t)
	for _, tc := range []struct {
		sentence string
		want     map[chat.Slot]string
	}{
		{"a warm clean with a big hall and a slapback, for a gigboard", map[chat.Slot]string{
			chat.SlotGain: "clean", chat.SlotRoom: "big hall", chat.SlotEcho: "slapback", chat.SlotDevice: "gigboard"}},
		{"something cavernous and glassy", map[chat.Slot]string{
			chat.SlotRoom: "big hall", chat.SlotGain: "clean"}},
		{"a rockabilly tone", map[chat.Slot]string{
			chat.SlotEcho: "slapback"}},
	} {
		got := make(map[chat.Slot]string)
		for _, match := range scorer.Score(tc.sentence) {
			got[match.Slot] = match.Value
			t.Logf("%q: %s %s %.3f", tc.sentence, match.Slot, match.Value, match.Score)
		}
		for slot, want := range tc.want {
			if got[slot] != want {
				t.Errorf("%q: %s = %q, want %q (all: %v)", tc.sentence, slot, got[slot], want, scorer.Score(tc.sentence))
			}
		}
	}
}

// TestAWordTheVocabularyLacksIsMissed: the miss list does not depend on the
// matcher, only the suggestion does.
func TestAWordTheVocabularyLacksIsMissed(t *testing.T) {
	scorer := embeddingScorer(t)
	missed := scorer.Missed("a shimmering clean")
	if len(missed) != 1 || missed[0] != "shimmering" {
		t.Fatalf("missed = %v, want shimmering", missed)
	}
	if value, score, ok := scorer.Suggest("shimmering", chat.SlotEcho); !ok || score <= 0 || value == "" {
		t.Fatalf("the nearest echo to shimmering should be offered, got %q %.3f", value, score)
	}
}
