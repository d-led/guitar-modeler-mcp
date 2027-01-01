package nux_test

import (
	"math"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/nux"
)

func TestCatalogCountsMatchTheDevice(t *testing.T) {
	// given the transcribed catalog (when), then each head carries the number of
	// models the device offers
	want := map[string]int{
		"amp": 29, "cab": 34, "comp": 3, "efx": 14, "eq": 2,
		"gate": 1, "mod": 14, "delay": 6, "reverb": 6, "wah": 1,
	}
	for head, count := range want {
		if got := len(nux.Effects(head)); got != count {
			t.Errorf("%s: %d models, want %d", head, got, count)
		}
	}
}

func TestEveryModelHasAUniqueIndexPerHeadAndUniqueKnobSlots(t *testing.T) {
	// given the catalog (when), then no two models on a head share an index,
	// and no model places two knobs on the same byte or names one twice
	for _, h := range nux.Heads() {
		seenIndex := map[int]string{}
		for _, e := range nux.Effects(h.Key) {
			if other, dup := seenIndex[e.Index]; dup {
				t.Errorf("%s: %s and %s share index %d", h.Key, other, e.Name, e.Index)
			}
			seenIndex[e.Index] = e.Name

			seenSlot := map[int]string{}
			seenName := map[string]bool{}
			for _, p := range e.Params {
				if other, dup := seenSlot[p.Slot]; dup {
					t.Errorf("%s/%s: %s and %s share slot %d", e.Name, e.Name, other, p.Name, p.Slot)
				}
				seenSlot[p.Slot] = p.Name
				if seenName[p.Name] {
					t.Errorf("%s: knob %q twice", e.Name, p.Name)
				}
				seenName[p.Name] = true
				if p.Slot < 0 || p.Slot >= nux.NumBytes {
					t.Errorf("%s.%s: slot %d is outside the payload", e.Name, p.Name, p.Slot)
				}
			}
		}
	}
}

func TestAmpsCarryTheHardwareTheyEmulate(t *testing.T) {
	// given the amp catalog (when), then the well-known models name their
	// original gear and the bass amps are marked bass
	jcm, ok := nux.EffectByName("Brit 800")
	if !ok {
		t.Fatal("Brit 800 not in catalog")
	}
	if !strings.Contains(nux.InspiredBy(jcm), "JCM800") {
		t.Fatalf("Brit 800 inspired by %q, want a JCM800", nux.InspiredBy(jcm))
	}
	if !nux.IsBassAmp("Bass Mate") {
		t.Fatal("Bass Mate should be a bass amp")
	}
	if nux.IsBassAmp("Jazz Clean") {
		t.Fatal("Jazz Clean is not a bass amp")
	}
}

func TestSupplementedCabsCarryTheirSpeakerConfiguration(t *testing.T) {
	// given the cab catalog (when), then a cab the community list leaves blank
	// still states the speakers its own name encodes
	hiwatt, ok := nux.EffectByName("HIWIRE412")
	if !ok {
		t.Fatal("HIWIRE412 not in catalog")
	}
	got := nux.InspiredBy(hiwatt)
	if !strings.Contains(got, "4x12") {
		t.Fatalf("HIWIRE412 inspired by %q, want its 4x12 speakers", got)
	}
}

func TestKnobValuesRoundTripThroughTheirFormatter(t *testing.T) {
	amp, _ := nux.EffectByName("Jazz Clean")
	cab, _ := nux.EffectByName("JZ120")
	delay, _ := nux.EffectByName("Digital Delay")

	cases := []struct {
		name      string
		def       nux.ParamDef
		value     float64
		wantByte  byte
		wantValue float64
		tolerance float64
	}{
		{"percent gain", paramNamed(t, amp, "Gain"), 70, 70, 70, 0},
		{"decibel cab level", paramNamed(t, cab, "Level"), 0, 50, 0, 0.01},
		{"hertz low cut", paramNamed(t, cab, "Low Cut"), 160, 50, 160, 0.01},
		{"hertz log high cut", paramNamed(t, cab, "High Cut"), 10000, 50, 10000, 1},
		{"tempo seconds", paramNamed(t, delay, "Time"), 0.5, 50, 0.503, 0.005},
		{"switch bright", paramNamed(t, amp, "Bright"), 1, 1, 1, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// given a knob and a value in its own unit (when it is written and
			// read back), then the byte is the position and the value survives
			if got := tc.def.Byte(tc.value); got != tc.wantByte {
				t.Fatalf("Byte(%g) = %d, want %d", tc.value, got, tc.wantByte)
			}
			if got := tc.def.Value(tc.def.Byte(tc.value)); math.Abs(got-tc.wantValue) > tc.tolerance {
				t.Fatalf("Value(Byte(%g)) = %g, want %g", tc.value, got, tc.wantValue)
			}
		})
	}
}

func TestTempoKnobsSpanTheirDelayTable(t *testing.T) {
	// given a tempo-formatted delay time
	delay, _ := nux.EffectByName("Digital Delay")
	time := paramNamed(t, delay, "Time")

	// when the ends of the knob are read
	low, high := time.Value(0), time.Value(100)

	// then they are the shortest and longest time the table states
	if math.Abs(low-time.TempoTable[0]) > 1e-6 {
		t.Fatalf("Value(0) = %g, want table start %g", low, time.TempoTable[0])
	}
	if math.Abs(high-time.TempoTable[len(time.TempoTable)-1]) > 1e-6 {
		t.Fatalf("Value(100) = %g, want table end %g", high, time.TempoTable[len(time.TempoTable)-1])
	}
}

func TestModelRegistryNamesTheTwoUnits(t *testing.T) {
	// given the model registry (when), then both units are listed with their
	// own patch extension and the plug pro is the default
	names := nux.Models()
	if len(names) != 2 {
		t.Fatalf("models = %v, want two units", names)
	}
	if nux.Default().Name != "mightyplugpro" {
		t.Fatalf("default = %q, want mightyplugpro", nux.Default().Name)
	}
	if m, ok := nux.ModelByName("NUX Mighty Space"); !ok || m.FileExt != ".mspatch" {
		t.Fatalf("Space = %+v (ok=%v)", m, ok)
	}
}
