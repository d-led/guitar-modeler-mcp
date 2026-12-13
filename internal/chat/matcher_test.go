package chat

import (
	"strings"
	"testing"
)

// TestASentenceNamesTheAnswersItMeans: the matcher is not a table of whole
// sentences; it learns the words of each answer from a few phrases and finds the
// answer a window of the sentence is closest to.
func TestASentenceNamesTheAnswersItMeans(t *testing.T) {
	scorer := DefaultScorer()
	for _, tc := range []struct {
		sentence string
		want     map[Slot]string
	}{
		{"a warm clean with a big hall and a slapback", map[Slot]string{
			SlotGain: "clean", SlotRoom: "big hall", SlotEcho: "slapback"}},
		{"something crunchy for classic rock, with a plate reverb", map[Slot]string{
			SlotGain: "crunch", SlotRoom: "plate"}},
		{"glassy clean with a huge hall", map[Slot]string{
			SlotGain: "clean", SlotRoom: "big hall"}},
		{"heavy djent tone with a tight small room", map[Slot]string{
			SlotGain: "highgain", SlotRoom: "small room"}},
		{"clean, no room, no echo", map[Slot]string{
			SlotGain: "clean", SlotRoom: "no room", SlotEcho: "no echo"}},
		{"write it for my GE200", map[Slot]string{
			SlotDevice: "ge200"}},
		{"a bass guitar tone", map[Slot]string{
			SlotGain: "bass", SlotInstrument: "bass"}},
	} {
		for slot, want := range tc.want {
			if got := bestValue(scorer, tc.sentence, slot); got != want {
				t.Errorf("%q: %s = %q, want %q (all matches: %v)", tc.sentence, slot, got, want, scorer.Score(tc.sentence))
			}
		}
	}
}

// TestATypoAndASpellingStillArrive: character n-grams carry the word across a
// doubled letter and across a space, which is where a table of exact words
// stops.
func TestATypoAndASpellingStillArrive(t *testing.T) {
	scorer := DefaultScorer()
	for _, sentence := range []string{"a slapbackk", "slap back", "SLAP-BACK!"} {
		if got := bestValue(scorer, sentence, SlotEcho); got != "slapback" {
			t.Errorf("%q: echo = %q, want slapback (%v)", sentence, got, scorer.Score(sentence))
		}
	}
}

// TestAWordThatMerelyLooksLikeAnAnswerIsNotOne: "shall" shares three of the four
// letters of "hall", and a matcher that only counted letters would hear a room.
func TestAWordThatMerelyLooksLikeAnAnswerIsNotOne(t *testing.T) {
	if got := bestValue(DefaultScorer(), "shall we write", SlotRoom); got != "" {
		t.Fatalf("shall matched a space: %q", got)
	}
}

// TestAnUnknownWordIsNamedNotGuessed: the miss list is the feature, and the
// nearest known answer is offered separately rather than applied.
func TestAnUnknownWordIsNamedNotGuessed(t *testing.T) {
	scorer := DefaultScorer()
	if missed := scorer.Missed("a shimmering clean"); len(missed) != 1 || missed[0] != "shimmering" {
		t.Fatalf("missed = %v, want shimmering", missed)
	}
	if got := bestValue(scorer, "a shimmering clean", SlotGain); got != "clean" {
		t.Fatalf("clean should still be heard beside the unknown word, got %q", got)
	}
	if _, score, ok := scorer.Suggest("shimmering", SlotEcho); !ok || score <= 0 {
		t.Fatalf("the nearest echo to shimmering should be offered, got %q %v %v", "wash", score, ok)
	}
}

// TestTheConfiguratorVocabularyIsAllHere: a word the draft accepts is a word the
// chat must hear, or the two surfaces disagree about what a player can say.
func TestTheConfiguratorVocabularyIsAllHere(t *testing.T) {
	known := make(map[string]bool)
	for _, v := range Values() {
		known[v.Name] = true
	}
	for _, word := range configuredValues() {
		if !known[word] {
			t.Errorf("the configurator accepts %q and the chat vocabulary does not list it", word)
		}
	}
}

// TestNumbersAreNotMissedWords: a tempo or a model number is not a word to
// complain about.
func TestNumbersAreNotMissedWords(t *testing.T) {
	if missed := DefaultScorer().Missed("dotted eighth at 96 bpm on a GE200"); len(missed) != 0 {
		t.Fatalf("missed = %v, want none", missed)
	}
}

// bestValue is the answer the sentence names for one slot, or "".
func bestValue(scorer Scorer, sentence string, slot Slot) string {
	for _, match := range scorer.Score(sentence) {
		if match.Slot == slot {
			return match.Value
		}
	}
	return ""
}

// TestEverySlotOffersTheWordsTheConfiguratorKnows is the option list a question
// prints: no slot may offer nothing.
func TestEverySlotOffersTheWordsTheConfiguratorKnows(t *testing.T) {
	for _, slot := range slotOrder {
		options := optionWords(slot, Values())
		if len(options) == 0 {
			t.Errorf("%s offers no answers", slot)
		}
		if text := QuestionText(slot, options); slot != SlotDevice && !strings.Contains(text, options[0]) {
			t.Errorf("%s question %q does not name the first answer %q", slot, text, options[0])
		}
	}
	if text := QuestionText(SlotTempo, nil); !strings.Contains(text, "beats per minute") {
		t.Fatalf("tempo question = %q", text)
	}
}
