package mooer

import (
	"strings"
	"testing"
)

// TestTheModModuleNamesEachModelsOwnKnobs: the MOD module stores five slots, but
// which knob a slot is depends on the model - a flanger's third slot is its
// feedback, a chorus puts its depth in the fourth - so a reader that named them
// Rate / Level / Depth for every model named the wrong knob twice over.
func TestTheModModuleNamesEachModelsOwnKnobs(t *testing.T) {
	for _, tc := range []struct {
		model string
		want  []string
	}{
		{"FLANGER", []string{"Rate", "Mix", "Feedback"}},
		{"JET FLANGER", []string{"Rate", "Mix", "Feedback"}},
		{"PHASER", []string{"Rate", "Level", "Depth"}},
		{"ANA-CHORUS", []string{"Rate", "Mix", "Tone", "Depth"}},
		{"ANA CHORUS", []string{"Rate", "Mix", "Tone", "Depth"}},
		{"SLOW GEAR", []string{"Rise", "Level"}},
		{"MONO PITCH", []string{"Pitch", "Mix", "Tone"}},
	} {
		got := ModuleKnobsFor("mod", tc.model)
		if !equalLabels(got, tc.want) {
			t.Errorf("%s knobs = %v, want %v", tc.model, got, tc.want)
		}
	}
}

// TestAModelTheTableDoesNotNameKeepsTheSharedKnobs: no invented names.
func TestAModelTheTableDoesNotNameKeepsTheSharedKnobs(t *testing.T) {
	if got, want := ModuleKnobsFor("mod", "MODERN FLANGER"), ModuleKnobs("mod"); !equalLabels(got, want) {
		t.Fatalf("an unnamed model's knobs = %v, want the shared %v", got, want)
	}
	if got, want := ModuleKnobsFor("delay", "TAPE"), ModuleKnobs("delay"); !equalLabels(got, want) {
		t.Fatalf("a module with no per-model table = %v, want the shared %v", got, want)
	}
}

// ge100ProOnlyMod are the modulation models the GE100 Pro adds to the nineteen
// every Mooer model here shares. They are not in the GE200's label table, and the
// GE100 Pro's own catalogue names them, so this table leaves them alone.
var ge100ProOnlyMod = map[string]bool{
	"DUAL PHASER": true, "MODERN PHASER": true, "FLANGER PRO": true, "MODERN FLANGER": true,
	"MODERN ROTARY": true, "OPTICAL TREMOLO": true, "OCTAVE": true, "PANNER": true,
}

// TestEverySharedModModelIsNamed: every modulation model the table serves is in
// it, so no model is half-named on any device this tool writes.
func TestEverySharedModModelIsNamed(t *testing.T) {
	for _, m := range Models() {
		for _, item := range m.Effects["mod"] {
			if ge100ProOnlyMod[strings.ToUpper(item.Name)] {
				continue
			}
			if _, ok := modKnobLabels[modKey(item.Name)]; !ok {
				t.Errorf("%s lists %q, which the knob table does not name", m.Name, item.Name)
			}
		}
	}
}

func equalLabels(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
