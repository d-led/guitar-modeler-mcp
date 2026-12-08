package configure

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestEnterWalksForwardAndTheLeftArrowComesBack: the wizard is one page a person
// can move around, so a question already answered can be answered again.
func TestEnterWalksForwardAndTheLeftArrowComesBack(t *testing.T) {
	model := press(start(twoQuestions()), "enter", "left", "down", "enter", "enter")

	if model.answers["first"] != "b" {
		t.Errorf("first = %q, want the answer changed after stepping back", model.answers["first"])
	}
	if model.answers["second"] != "one" {
		t.Errorf("second = %q, want the first option", model.answers["second"])
	}
}

// TestSteppingBackForgetsTheAnswersAfterIt: a question answered after the one
// stepped back to is asked again, so a changed answer cannot leave a stale one
// behind it.
func TestSteppingBackForgetsTheAnswersAfterIt(t *testing.T) {
	model := press(start(twoQuestions()), "enter", "enter", "left", "down", "enter", "enter")

	if model.answers["second"] != "two" {
		t.Errorf("second = %q, want the answer given after going back", model.answers["second"])
	}
}

// TestAnEchoInTempoBringsTheBeatAndTheNoteValue: the questions follow the answers,
// so the beat is only asked about when the echo is measured against it.
func TestAnEchoInTempoBringsTheBeatAndTheNoteValue(t *testing.T) {
	given := Answers{Device: "gigboard", Instrument: "guitar", Gain: "crunch", Room: "hall"}

	if hasHeader(Steps(given, map[string]string{headerEcho: "no echo"}, nil), headerTempo) {
		t.Error("an echo with a fixed time needs no beat")
	}
	withTempo := Steps(given, map[string]string{headerEcho: "in tempo"}, nil)
	if !hasHeader(withTempo, headerTempo) || !hasHeader(withTempo, headerDivision) {
		t.Errorf("an echo in tempo needs the beat and the note value: %+v", withTempo)
	}
}

// TestATypedNumberBecomesTheBeat: the beat is typed, not picked.
func TestATypedNumberBecomesTheBeat(t *testing.T) {
	model := press(start(withTempoStep()), "enter", "enter", "9", "6", "enter")

	if model.answers[headerTempo] != "96" {
		t.Errorf("tempo = %q, want the number that was typed", model.answers[headerTempo])
	}
}

// TestEnterOnAnEmptyBeatKeepsTheOffer: a text question starts with a number in it,
// so enter alone answers it.
func TestEnterOnAnEmptyBeatKeepsTheOffer(t *testing.T) {
	model := press(start(withTempoStep()), "enter", "enter", "enter")

	if model.answers[headerTempo] != "120" {
		t.Errorf("tempo = %q, want the offer kept", model.answers[headerTempo])
	}
}

// TestLeavingTheWizardIsACancellation: q is a decision, and the caller can tell it
// apart from an answer that went wrong.
func TestLeavingTheWizardIsACancellation(t *testing.T) {
	model := press(start(twoQuestions()), "q")

	if !model.cancelled {
		t.Fatalf("q should leave the wizard")
	}
	if answer := model.answers["first"]; answer != "" {
		t.Errorf("nothing should be answered after leaving, got %q", answer)
	}
}

// TestTheScreenShowsTheQuestionTheProgressAndTheKeys: a wizard a person drives
// alone has to say where they are, what the options are and what the keys do.
func TestTheScreenShowsTheQuestionTheProgressAndTheKeys(t *testing.T) {
	screen := start(twoQuestions()).View()

	for _, want := range []string{"first", "1 of 2", "▸ a", "enter next", "q quit"} {
		if !strings.Contains(screen, want) {
			t.Errorf("the screen is missing %q:\n%s", want, screen)
		}
	}
}

// TestTheCursorStartsOnTheAnswerAlreadyGiven: a question that already has an
// answer shows the cursor on it, so a person can see what they picked.
func TestTheCursorStartsOnTheAnswerAlreadyGiven(t *testing.T) {
	if index := chosenIndex(Step{Options: []string{"a", "b"}}, "b"); index != 1 {
		t.Errorf("cursor on %d, want the answered option", index)
	}
}

// start is the wizard at its first question.
func start(flow Flow) wizard {
	return wizard{flow: flow, answers: map[string]string{}}
}

// press runs the named keys through the model, as a terminal would.
func press(model wizard, keys ...string) wizard {
	for _, key := range keys {
		updated, _ := model.Update(keyMsg(key))
		model = updated.(wizard)
	}
	return model
}

// keyMsg is the message bubbletea delivers for a named key.
func keyMsg(name string) tea.KeyMsg {
	switch name {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "left":
		return tea.KeyMsg{Type: tea.KeyLeft}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(name)}
}

// twoQuestions is a flow that does not depend on its answers.
func twoQuestions() Flow {
	return func(map[string]string) []Step {
		return []Step{
			{Header: "first", Options: []string{"a", "b"}},
			{Header: "second", Options: []string{"one", "two"}},
		}
	}
}

// withTempoStep is twoQuestions and then a typed beat.
func withTempoStep() Flow {
	return func(answers map[string]string) []Step {
		return append(twoQuestions()(answers), Step{Header: headerTempo, Default: "120"})
	}
}

// hasHeader reports whether a question with this header is in the steps.
func hasHeader(steps []Step, header string) bool {
	for _, step := range steps {
		if step.Header == header {
			return true
		}
	}
	return false
}

// TestTheWizardAsksEverythingInOrderWhenNoFlagAnswered: the five choices a player
// makes, in the order they think of them, with nothing repeated.
func TestTheWizardAsksEverythingInOrderWhenNoFlagAnswered(t *testing.T) {
	steps := Steps(Answers{}, map[string]string{}, []string{"gigboard", "thr"})

	want := []string{headerDevice, headerInstrument, headerGain, headerRoom, headerEcho}
	if len(steps) != len(want) {
		t.Fatalf("questions = %+v, want %d", steps, len(want))
	}
	for i, header := range want {
		if steps[i].Header != header {
			t.Errorf("question %d is %q, want %q", i+1, steps[i].Header, header)
		}
	}
}
