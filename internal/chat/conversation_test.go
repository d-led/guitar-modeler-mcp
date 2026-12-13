package chat

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/configure"
)

// TestTheChatAsksForWhatTheSentenceLeftOut: the sentence fills what it can, and
// the open question is the first thing the draft would refuse without.
func TestTheChatAsksForWhatTheSentenceLeftOut(t *testing.T) {
	conversation := NewConversation(DefaultScorer(), Values(), configure.Answers{Device: "ge200"})

	turn := conversation.Say("with a big hall")
	if turn.Answers.Room != "big hall" {
		t.Fatalf("space = %q, want big hall", turn.Answers.Room)
	}
	if turn.Open != SlotGain || turn.Ready {
		t.Fatalf("open = %q ready = %v, want the gain character still open", turn.Open, turn.Ready)
	}
	if !contains(turn.Options, "clean") {
		t.Fatalf("the gain question offers %v", turn.Options)
	}

	if turn = conversation.Say("clean"); !turn.Ready {
		t.Fatalf("after the gain the preset should be ready, open = %q", turn.Open)
	}
}

// TestANoteValueBringsTheEchoItBelongsTo: a note value only exists for an echo
// measured against the beat, so naming one names the other.
func TestANoteValueBringsTheEchoItBelongsTo(t *testing.T) {
	conversation := NewConversation(DefaultScorer(), Values(), configure.Answers{Device: "ge200", Gain: "clean"})

	turn := conversation.Say("dotted eighth at 96")
	if !turn.Ready {
		t.Fatalf("ready = false, open = %q", turn.Open)
	}
	want := configure.Answers{Device: "ge200", Gain: "clean", Echo: "in tempo", Division: "dotted eighth", TempoBPM: 96}
	if turn.Answers != want {
		t.Fatalf("answers = %+v, want %+v", turn.Answers, want)
	}
}

// TestAnEchoInTempoAsksForItsNumbersOneAtATime: the echo brings the note value
// and then the tempo, and only then is the preset whole.
func TestAnEchoInTempoAsksForItsNumbersOneAtATime(t *testing.T) {
	conversation := NewConversation(DefaultScorer(), Values(), configure.Answers{Device: "ge200", Gain: "edge"})

	if turn := conversation.Say("an echo in tempo"); turn.Open != SlotDivision {
		t.Fatalf("open = %q, want the note value", turn.Open)
	}
	if turn := conversation.Say("eighth note"); turn.Open != SlotTempo {
		t.Fatalf("open = %q, want the tempo", turn.Open)
	}
	turn := conversation.Say("at 120")
	if !turn.Ready || turn.Answers.TempoBPM != 120 || turn.Answers.Division != "eighth note" {
		t.Fatalf("answers = %+v, ready = %v", turn.Answers, turn.Ready)
	}
}

// TestALaterSentenceChangesAnEarlierAnswer: this is a conversation, not a form.
func TestALaterSentenceChangesAnEarlierAnswer(t *testing.T) {
	conversation := NewConversation(DefaultScorer(), Values(), configure.Answers{Device: "ge200"})

	conversation.Say("clean with a small room")
	if turn := conversation.Say("actually make it a crunch"); turn.Answers.Gain != "crunch" {
		t.Fatalf("gain = %q, want the later crunch", turn.Answers.Gain)
	}
}

// TestTheDeviceIsAskedForFirst: the writer refuses a preset with no target, so
// that is the first question while nothing else has been said.
func TestTheDeviceIsAskedForFirst(t *testing.T) {
	conversation := NewConversation(DefaultScorer(), Values(), configure.Answers{})
	if turn := conversation.Say("a clean tone"); turn.Open != SlotDevice {
		t.Fatalf("open = %q, want the device", turn.Open)
	}
	if turn := conversation.Say("my GE200"); turn.Answers.Device != "ge200" {
		t.Fatalf("device = %q, want ge200", turn.Answers.Device)
	}
}

// TestBassNamesTheGainAndTheInstrument: the same word answers both questions a
// bass tone raises, and the draft needs both.
func TestBassNamesTheGainAndTheInstrument(t *testing.T) {
	turn := NewConversation(DefaultScorer(), Values(), configure.Answers{Device: "ge200"}).Say("a bass guitar with no room")
	if turn.Answers.Gain != "bass" || turn.Answers.Instrument != "bass" {
		t.Fatalf("answers = %+v, want the bass gain and the bass instrument", turn.Answers)
	}
}

// TestAWholeSentenceDraftsTheSameRecipeAsTheFlags: the chat is another way to
// fill the configurator's answers, so its sentences and the flags must meet at
// the same recipe.
func TestAWholeSentenceDraftsTheSameRecipeAsTheFlags(t *testing.T) {
	turn := NewConversation(DefaultScorer(), Values(), configure.Answers{}).
		Say("a warm clean with a big hall and a slapback for a GE200")
	if !turn.Ready {
		t.Fatalf("the sentence should be whole, open = %q (missed %v)", turn.Open, turn.Missed)
	}

	fromWords, err := configure.Build(turn.Answers)
	if err != nil {
		t.Fatalf("build from the chat: %v", err)
	}
	fromFlags, err := configure.Build(configure.Answers{
		Device: "ge200", Gain: "clean", Room: "big hall", Echo: "slapback",
	})
	if err != nil {
		t.Fatalf("build from the flags: %v", err)
	}
	if fromWords.GainClass != fromFlags.GainClass {
		t.Fatalf("gain class = %q, want %q", fromWords.GainClass, fromFlags.GainClass)
	}
	if len(fromWords.Ingredients) != len(fromFlags.Ingredients) {
		t.Fatalf("ingredients = %d, want %d", len(fromWords.Ingredients), len(fromFlags.Ingredients))
	}
}

// TestTheUnknownWordIsReportedAndAnAnswerIsOffered: the miss list is the feature;
// the suggestion is offered, never applied.
func TestTheUnknownWordIsReportedAndAnAnswerIsOffered(t *testing.T) {
	turn := NewConversation(DefaultScorer(), Values(), configure.Answers{Device: "ge200"}).
		Say("a shimmering clean")
	if len(turn.Missed) != 1 || turn.Missed[0] != "shimmering" {
		t.Fatalf("missed = %v, want shimmering", turn.Missed)
	}
	if turn.Answers.Gain != "clean" {
		t.Fatalf("the known word should still land, gain = %q", turn.Answers.Gain)
	}
	if turn.Suggestion == "" {
		t.Fatalf("an unknown word should offer the nearest answer, got none")
	}
}

// TestATypoIsOfferedThePhraseItNearlyWas: "slapbackk" is one key off a word the
// vocabulary knows, so the answer offers that word instead of stopping at
// "unknown".
func TestATypoIsOfferedThePhraseItNearlyWas(t *testing.T) {
	turn := NewConversation(DefaultScorer(), Values(), configure.Answers{Device: "ge200"}).
		Say("a warm clean with a slapbackk")
	if turn.Suggestion != "slapback" {
		t.Fatalf("suggestion = %q, want slapback for slapbackk", turn.Suggestion)
	}
}

// TestAnUnknownWordIsOfferedAToneAnswer: an unknown word describes the tone, so
// the answer offered is a gain, a space or an echo - never the instrument the
// sentence is played on, whose short words sit closest to every "-ing" adjective.
func TestAnUnknownWordIsOfferedAToneAnswer(t *testing.T) {
	turn := NewConversation(DefaultScorer(), Values(), configure.Answers{Device: "ge200"}).
		Say("a shimmering clean")
	if turn.Suggestion == "" {
		t.Fatalf("no answer offered for an unknown word")
	}
	if contains([]string{"guitar", "bass", "six string", "ge200"}, turn.Suggestion) {
		t.Fatalf("suggestion = %q, want a gain, a space or an echo", turn.Suggestion)
	}
}

func contains(words []string, word string) bool {
	for _, w := range words {
		if w == word {
			return true
		}
	}
	return false
}
