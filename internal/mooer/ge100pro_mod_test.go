package mooer

import "testing"

// TestEveryGE100ProModelHasTheKnobsItsCatalogueNames: the module tables are keyed by
// model index and the catalogue prints each model's knobs, so for every model of every
// module that names its own knobs, the table has to carry exactly that many - one short
// and a knob the device shows can never be read or written.
func TestEveryGE100ProModelHasTheKnobsItsCatalogueNames(t *testing.T) {
	for _, module := range []string{"fx", "mod", "delay"} {
		for model := range ge100ProEffects[module] {
			knobs := ge100ProModules[module].knobsOf(uint8(model))
			if want := ge100ProKnobCount(module, uint8(model)); len(knobs) != want {
				t.Errorf("%s model %d (%s) has %d knobs, the catalogue names %d",
					module, model, ge100ProEffects[module][model].Name, len(knobs), want)
			}
		}
	}
}

// TestTheGE100ProNamesTheFXModelsOwnKnobs: its catalogue calls a wah's sliders by what
// they are - a rate and a range on the auto wah, a sens and a level on the compressor -
// where the shared table counted Q and Position on every one of them.
func TestTheGE100ProNamesTheFXModelsOwnKnobs(t *testing.T) {
	for _, tc := range []struct {
		model string
		want  []string
	}{
		{"CRY WAH", []string{"Q", "Position", "Peak", "Level"}},
		{"AUTO WAH", []string{"Rate", "Range", "Peak", "Level"}},
		{"S-COMP", []string{"Sens", "Level"}},
		{"DELUXE COMP", []string{"Attack", "RELEASE", "Thres", "Ratio", "MIX", "Level"}},
	} {
		if got := ModuleKnobsFor("ge100pro", "fx", tc.model); !equalLabels(got, tc.want) {
			t.Errorf("%s knobs = %v, want %v", tc.model, got, tc.want)
		}
	}
}

// TestTheGE100ProNamesTheModulationModelsOwnKnobs: its catalogue names the sliders, so a
// tremolo's second knob is its Intensity and a slow gear has no depth at all - the
// shared table would have called them Level and Depth.
func TestTheGE100ProNamesTheModulationModelsOwnKnobs(t *testing.T) {
	for _, tc := range []struct {
		model string
		want  []string
	}{
		{"OPTICAL TREMOLO", []string{"Speed", "Intensity", "Tone"}},
		{"SLOW GEAR", []string{"Rise", "Level"}},
		{"ANA CHORUS", []string{"Rate", "Mix", "Tone", "Depth"}},
		{"MODERN FLANGER", []string{"Rate", "Feedback", "Delay", "Tone", "Mix"}},
	} {
		if got := ModuleKnobsFor("ge100pro", "mod", tc.model); !equalLabels(got, tc.want) {
			t.Errorf("%s knobs = %v, want %v", tc.model, got, tc.want)
		}
	}
}

// TestGE100ProFXRoundTripKeepsTheExtraSliders: the larger compressors store five or six
// sliders, so the ones past the shared four have to survive a write and a read - that is
// what the preset's fifth and sixth fx slots are for.
func TestGE100ProFXRoundTripKeepsTheExtraSliders(t *testing.T) {
	m, ok := ModelByName("ge100pro")
	if !ok {
		t.Fatal("the GE100 Pro should be in the model list")
	}
	model, ok := m.EffectIndex("fx", "DELUXE COMP")
	if !ok {
		t.Fatal("the GE100 Pro should list a deluxe comp")
	}
	p := New()
	p.FX = FX{Enabled: true, Type: model, Q: 10, Position: 20, Peak: 30, Level: 40, Param5: 50, Param6: 60}

	back, err := UnmarshalMOFor(m, MarshalMOFor(m, p))
	if err != nil {
		t.Fatalf("UnmarshalMOFor: %v", err)
	}
	if back.FX.Param5 != 50 || back.FX.Param6 != 60 {
		t.Fatalf("fifth and sixth sliders = %d and %d, want 50 and 60", back.FX.Param5, back.FX.Param6)
	}
	if back.FX.Q != 10 || back.FX.Level != 40 {
		t.Fatalf("first and fourth sliders = %d and %d, want 10 and 40", back.FX.Q, back.FX.Level)
	}
}

// TestGE100ProModRoundTripKeepsTheExtraKnobs: a five-knob model stores two sliders past
// the shared three, and they have to survive a write and a read.
func TestGE100ProModRoundTripKeepsTheExtraKnobs(t *testing.T) {
	m, ok := ModelByName("ge100pro")
	if !ok {
		t.Fatal("the GE100 Pro should be in the model list")
	}
	model, ok := m.EffectIndex("mod", "MODERN FLANGER")
	if !ok {
		t.Fatal("the GE100 Pro should list a modern flanger")
	}
	p := New()
	p.Mod = Mod{Enabled: true, Type: model, Rate: 12, Level: 34, Depth: 56, Param4: 78, Param5: 90}

	back, err := UnmarshalMOFor(m, MarshalMOFor(m, p))
	if err != nil {
		t.Fatalf("UnmarshalMOFor: %v", err)
	}
	if back.Mod.Param4 != 78 || back.Mod.Param5 != 90 {
		t.Fatalf("fourth and fifth knobs = %d and %d, want 78 and 90", back.Mod.Param4, back.Mod.Param5)
	}
	if back.Mod.Rate != 12 || back.Mod.Depth != 56 {
		t.Fatalf("rate and depth = %d and %d, want 12 and 56", back.Mod.Rate, back.Mod.Depth)
	}
}
