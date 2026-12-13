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
		got := ModuleKnobsFor("ge200", "mod", tc.model)
		if !equalLabels(got, tc.want) {
			t.Errorf("%s knobs = %v, want %v", tc.model, got, tc.want)
		}
	}
}

// TestAModelTheTableDoesNotNameKeepsTheSharedKnobs: no invented names.
func TestAModelTheTableDoesNotNameKeepsTheSharedKnobs(t *testing.T) {
	if got, want := ModuleKnobsFor("ge200", "mod", "MODERN FLANGER"), ModuleKnobs("mod"); !equalLabels(got, want) {
		t.Fatalf("an unnamed model's knobs = %v, want the shared %v", got, want)
	}
	if got, want := ModuleKnobsFor("ge150pro", "delay", "DUAL DELAY"),
		[]string{"Level", "Feedback", "Time", "Subdivision", "Param5", "Param6"}; !equalLabels(got, want) {
		t.Fatalf("the GE150 Pro's record holds no second time, so its dual delay = %v, want %v", got, want)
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
		got := ModuleKnobsFor("ge200", "delay", tc.model)
		if !equalLabels(got, tc.want) {
			t.Errorf("%s knobs = %v, want %v", tc.model, got, tc.want)
		}
	}
}

// TestTheClassicGE150NamesTheDualDelaysTwoHeads: the .mo record keeps one time
// field, but the classic GE150 writes JSON, and its own app gives the dual delay two
// heads - TIME A / SUB A / TIME B / SUB B. Reading them as "Time" and two params
// nobody set named the second head's time after a slot.
func TestTheClassicGE150NamesTheDualDelaysTwoHeads(t *testing.T) {
	want := []string{"Level", "Feedback", "Time A", "Sub A", "Time B", "Sub B"}
	if got := ModuleKnobsFor("ge150", "delay", "DUAL DELAY"); !equalLabels(got, want) {
		t.Fatalf("the classic GE150's dual delay = %v, want %v", got, want)
	}
}

// TestADeviceThatNamesNoDelayKeepsTheGERecordNames: a device whose record the .mo
// layout describes names the same knobs, so the JSON device's dual delay is the only
// difference between the two tables.
func TestADeviceThatNamesNoDelayKeepsTheGERecordNames(t *testing.T) {
	for _, device := range []string{"ge150pro", "ge100pro"} {
		if got, want := ModuleKnobsFor(device, "delay", "TAPE"), []string{"Level", "Feedback", "Time", "Sub-D"}; !equalLabels(got, want) {
			t.Errorf("%s tape delay = %v, want %v", device, got, want)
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
// lists is named, so no device half-names a delay - except the two-head delay on a
// device whose record keeps one time, where the model has no second head to name. The
// GE100 Pro's extra models are named by its own catalogue.
func TestEverySharedDelayModelIsNamed(t *testing.T) {
	for _, m := range Models() {
		for _, item := range m.Effects["delay"] {
			if m.Knobs != nil {
				continue
			}
			_, named := knobLabelsFor(m.Name, "delay")[modKey(item.Name)]
			noSecondHead := modKey(item.Name) == modKey("DUAL DELAY") && !KeepsSecondDelayTime(m.Name)
			if !named && !noSecondHead {
				t.Errorf("%s lists %q, which the delay knob table does not name", m.Name, item.Name)
			}
		}
	}
}

// TestTheFamilyFXModelsAreNamedByTheirOwnKnobs: the firmware names a wah's sliders and
// a compressor's sliders differently from one another, so an auto wah's second knob is
// its Range and a compressor's first is its Attack - not the shared Q and Position.
func TestTheFamilyFXModelsAreNamedByTheirOwnKnobs(t *testing.T) {
	for _, tc := range []struct {
		model string
		want  []string
	}{
		{"CRY WAH", []string{"Q", "Position", "Peak", "Level"}},
		{"AUTO WAH", []string{"Rate", "Range", "Peak", "Level"}},
		{"TOUCH WAH", []string{"Attack", "Sens", "Peak", "Level"}},
		{"YELLOW COMP", []string{"Attack", "Thres", "Ratio", "Level"}},
	} {
		if got := ModuleKnobsFor("ge200", "fx", tc.model); !equalLabels(got, tc.want) {
			t.Errorf("%s knobs = %v, want %v", tc.model, got, tc.want)
		}
	}
}

// TestEveryFamilyFXModelIsNamed: every fx model the family lists has its own row, so no
// device reports the shared names for a model whose knobs are its own.
func TestEveryFamilyFXModelIsNamed(t *testing.T) {
	for _, m := range Models() {
		if m.Knobs != nil {
			continue
		}
		for _, item := range m.Effects["fx"] {
			if _, ok := fxKnobLabels[modKey(item.Name)]; !ok {
				t.Errorf("%s lists %q, which the fx knob table does not name", m.Name, item.Name)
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
