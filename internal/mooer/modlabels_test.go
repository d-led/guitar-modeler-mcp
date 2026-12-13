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
	if got, want := ModuleKnobsFor("delay", "DUAL DELAY"), ModuleKnobs("delay"); !equalLabels(got, want) {
		t.Fatalf("the dual delay keeps the shared knobs = %v, want %v", got, want)
	}
}

// TestTheDelayModuleNamesEachModelsOwnKnobs: a delay shows four knobs, and the
// fourth slot is the note division - not a fifth knob the device never shows. The
// dynamic delay's threshold is the fifth, so it is named rather than left as
// Param5.
func TestTheDelayModuleNamesEachModelsOwnKnobs(t *testing.T) {
	for _, tc := range []struct {
		model string
		want  []string
	}{
		{"TAPE", []string{"Level", "Feedback", "Time", "Sub-D"}},
		{"PINGPONG", []string{"Level", "Feedback", "Time", "Sub-D"}},
		{"DYNAMIC", []string{"Level", "Feedback", "Time", "Sub-D", "Thres"}},
	} {
		got := ModuleKnobsFor("delay", tc.model)
		if !equalLabels(got, tc.want) {
			t.Errorf("%s knobs = %v, want %v", tc.model, got, tc.want)
		}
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

// TestEverySharedDelayModelIsNamed: every delay model a device this tool writes
// lists is named, so no device half-names a delay. The GE100 Pro's extra models
// are named by its own catalogue, and the dual delay is the one documented
// exception (see delayKnobLabels).
func TestEverySharedDelayModelIsNamed(t *testing.T) {
	for _, m := range Models() {
		for _, item := range m.Effects["delay"] {
			if m.Knobs != nil || modKey(item.Name) == modKey("DUAL DELAY") {
				continue
			}
			if _, ok := delayKnobLabels[modKey(item.Name)]; !ok {
				t.Errorf("%s lists %q, which the delay knob table does not name", m.Name, item.Name)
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
