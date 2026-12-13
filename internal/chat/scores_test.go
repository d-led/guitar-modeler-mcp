package chat

import "testing"

// TestTheNumbersTheThresholdSitsBetween pins what the reporting threshold
// separates: a phrase from the vocabulary scores a clean 1, a doubled letter stays
// well above the line, and a word that shares letters without sharing a word is
// not reported at all.
func TestTheNumbersTheThresholdSitsBetween(t *testing.T) {
	scorer := DefaultScorer()
	if match := matchFor(t, scorer, "huge hall", SlotRoom); match.Score < 0.99 {
		t.Fatalf("huge hall scored %.3f, want the phrase's own 1", match.Score)
	}
	if match := matchFor(t, scorer, "a slapbackk", SlotEcho); match.Score < minScore+0.1 {
		t.Fatalf("a typo scored %.3f, want well above %.2f", match.Score, minScore)
	}
	if got := bestValue(scorer, "shall we write", SlotRoom); got != "" {
		t.Fatalf("shall matched the space %q", got)
	}
}

func matchFor(t *testing.T, scorer *NgramScorer, sentence string, slot Slot) Match {
	t.Helper()
	for _, match := range scorer.Score(sentence) {
		if match.Slot == slot {
			return match
		}
	}
	t.Fatalf("%q named no %s", sentence, slot)
	return Match{}
}
