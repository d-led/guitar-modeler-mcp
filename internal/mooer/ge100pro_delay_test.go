package mooer

import "testing"

// TestTheGE100ProNamesTheDelayModelsItCanAddress: the device's own catalogue names each
// delay model's knobs in wire order, so the models with more than four are named too -
// the dynamic delay's threshold and the dual delay's second time and division, which
// the shared four-knob list would have dropped.
func TestTheGE100ProNamesTheDelayModelsItCanAddress(t *testing.T) {
	for _, tc := range []struct {
		model string
		want  []string
	}{
		{"DIGITAL", []string{"Level", "Feedback", "Time", "Sub-D"}},
		{"DYNAMIC", []string{"Level", "Feedback", "Time", "Sub-D", "Thres"}},
		{"DUAL DELAY", []string{"Level", "Feedback", "Time A", "Sub A", "Time B", "Sub B"}},
		{"GALAXY", []string{"Level", "Feedback", "Time", "Sub-D", "Mod Rate", "Mod Depth"}},
	} {
		if got := ModuleKnobsFor("ge100pro", "delay", tc.model); !equalLabels(got, tc.want) {
			t.Errorf("%s knobs = %v, want %v", tc.model, got, tc.want)
		}
	}
}

// TestGE100ProDelayRoundTripKeepsEveryKnob: a preset carries the values the named knobs
// stand for, so the second head's time and both extra sliders have to survive a write
// and a read.
func TestGE100ProDelayRoundTripKeepsEveryKnob(t *testing.T) {
	m, ok := ModelByName("ge100pro")
	if !ok {
		t.Fatal("the GE100 Pro should be in the model list")
	}
	p := New()
	p.Delay = Delay{
		Enabled: true, Type: ge100ProDualDelay, Level: 60, Feedback: 40,
		TimeMS: 350, TimeBMS: 640, Subdivision: 1, Param6: 2,
	}

	back, err := UnmarshalMOFor(m, MarshalMOFor(m, p))
	if err != nil {
		t.Fatalf("UnmarshalMOFor: %v", err)
	}
	if back.Delay.Type != ge100ProDualDelay {
		t.Fatalf("delay model = %d, want %d", back.Delay.Type, ge100ProDualDelay)
	}
	if back.Delay.TimeMS != 350 || back.Delay.TimeBMS != 640 || back.Delay.Param6 != 2 {
		t.Fatalf("times = %d and %d, division B = %d, want 350, 640 and 2",
			back.Delay.TimeMS, back.Delay.TimeBMS, back.Delay.Param6)
	}
}

// TestTheGE100ProDelayModelIndexesMatchTheCatalogue: the knob tables are keyed by model
// index, so the indexes those tables special-case have to be the models the catalogue
// lists in those places.
func TestTheGE100ProDelayModelIndexesMatchTheCatalogue(t *testing.T) {
	m, _ := ModelByName("ge100pro")
	for index, want := range map[uint8]string{
		ge100ProDynamicDelay: "DYNAMIC",
		ge100ProDualDelay:    "DUAL DELAY",
		ge100ProSweepDelay:   "SWEEP",
		ge100ProVintageDelay: "VINTAGE",
		ge100ProGalaxyDelay:  "GALAXY",
	} {
		if got := m.EffectName("delay", index); got != want {
			t.Errorf("delay model %d = %q, want %q", index, got, want)
		}
	}
}
