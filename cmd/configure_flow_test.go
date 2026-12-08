package cmd

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/configure"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// TestTheConfigureWizardStartsWithARecipeAndEndsWithTheOutput: the shelf is the
// first thing offered, the recipe's own effects follow it, and the output is the
// last question.
func TestTheConfigureWizardStartsWithARecipeAndEndsWithTheOutput(t *testing.T) {
	flow := configureFlow(shelf(t), configure.Answers{}, false)

	first := flow(nil)
	if len(first) != 1 || first[0].Header != headerStart {
		t.Fatalf("the wizard opened with %+v, want the starting point alone", first)
	}
	if !containsLabel(first[0].Options, wordsChoice) {
		t.Errorf("the starting point should offer words as well: %v", first[0].Options)
	}

	answers := map[string]string{headerStart: "High Gain Lead (highgain)"}
	steps := flow(answers)
	if last := steps[len(steps)-1]; last.Header != headerOutput {
		t.Fatalf("the last question is %q, want the output", last.Header)
	}
	if !asksEffects(steps) {
		t.Errorf("a recipe's effects should be offered: %+v", steps)
	}
}

// TestTheMappingQuestionLeavesTheSketchNeutralFirst: a device is a place to put the
// sketch, so the neutral preset is the first answer and the units follow it.
func TestTheOutputQuestionOffersTheUnitsByTheirNames(t *testing.T) {
	choices := outputChoices()

	if choices[0] != neutralChoice {
		t.Errorf("the first answer is %q, want the sketch left neutral", choices[0])
	}
	for _, want := range []string{"HeadRush Gigboard", "Yamaha THR-II"} {
		if !containsLabel(choices, want) {
			t.Errorf("the mapping question does not offer %q: %v", want, choices)
		}
	}
}

// TestTheWordsPathAsksTheQuestionsItAlwaysDid: saying it in words brings the gain
// character, the space and the echo, and still finishes with the output.
func TestTheWordsPathAsksTheQuestionsItAlwaysDid(t *testing.T) {
	steps := configureFlow(shelf(t), configure.Answers{}, false)(map[string]string{headerStart: wordsChoice})

	for _, want := range []string{"instrument", "gain character", "space", "echo"} {
		if !hasHeader(steps, want) {
			t.Errorf("the words path is missing %q: %+v", want, steps)
		}
	}
	if last := steps[len(steps)-1]; last.Header != headerOutput {
		t.Errorf("the last question is %q, want the output", last.Header)
	}
}

// TestARecipeIsDraftedWithOnlyTheEffectsKept: the picked recipe is the draft, and
// the effect the person dropped is not in it.
func TestARecipeIsDraftedWithOnlyTheEffectsKept(t *testing.T) {
	choices := map[string]string{
		headerStart:  "Classic Crunch (crunch)",
		headerOutput: "HeadRush Gigboard",
	}
	for _, step := range configureFlow(shelf(t), configure.Answers{}, false)(choices) {
		if strings.HasPrefix(step.Header, "keep the") {
			choices[step.Header] = "drop"
		}
	}

	draft, err := draftChosen(configureFlags{}, shelf(t), choices, "gigboard")
	if err != nil {
		t.Fatalf("draft: %v", err)
	}
	if amp := blockOfRoleIn(t, draft.Preset, "amp"); amp.Model == "" {
		t.Error("a recipe without its effects still has an amp")
	}
	effects := 0
	for _, block := range draft.Preset.Blocks() {
		if block.Role == xchange.RoleFX {
			effects++
		}
	}
	if effects != 0 {
		t.Errorf("the effects were dropped, so none should remain: %+v", draft.Preset.Blocks())
	}
}

// TestTheChosenOutputIsTheDeviceWrittenFor: the menu label is for reading, the id
// is for writing, and neutral means no device file at all.
func TestTheChosenOutputIsTheDeviceWrittenFor(t *testing.T) {
	device, irOnly, err := chosenOutput(configureFlags{device: "gigboard"}, map[string]string{headerOutput: "Yamaha THR-II"})
	if err != nil || device != "thr" || irOnly {
		t.Errorf("chose %q (neutral %v, %v), want thr", device, irOnly, err)
	}

	if device, irOnly, err := chosenOutput(configureFlags{device: "thr"}, map[string]string{headerOutput: neutralChoice}); err != nil || !irOnly || device != "thr" {
		t.Errorf("neutral chose %q (neutral %v, %v), want the flag's device and no file", device, irOnly, err)
	}
}
