package nux_test

import (
	"math"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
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

func TestAmpsAreAttributedAsNUXNamesThem(t *testing.T) {
	// given the amp head (when a model is asked what it stands for), then the
	// hardware is the one NUX's own model list names for it, which is not
	// always the MG-30 list the community catalog was transcribed from
	want := map[string]string{
		"Super Rvb":  "Fender '65 Super Reverb",
		"Brit 2000":  "Marshall JCM2000 DSL 100",
		"Brit Blues": "Marshall 1962 Bluesbreaker",
		"Budda":      "Budda Superdrive 18",
		"Hiwire":     "Hiwatt Custom 100 DR103",
	}
	for model, hardware := range want {
		amp, ok := nux.EffectByName(model)
		if !ok {
			t.Fatalf("%s not in catalog", model)
		}
		if got := nux.InspiredBy(amp); got != hardware {
			t.Errorf("%s inspired by %q, want %q", model, got, hardware)
		}
	}
}

func TestEveryAmpNamesTheHardwareItStandsFor(t *testing.T) {
	// given the amp head (when each model is asked what it stands for), then
	// none is left unnamed, because a model with no hardware cannot be paired
	// with another device's
	for _, amp := range nux.Amps() {
		if nux.InspiredBy(amp) == "" {
			t.Errorf("%s names no hardware", amp.Name)
		}
	}
}

func TestCabinetsStateTheirSpeakersAndTheBassOnesSaySo(t *testing.T) {
	// given the cabinet head (when each model is asked what it stands for),
	// then a guitar or bass cabinet states the speaker configuration the
	// matcher pairs by, and a bass cabinet says it is one in words
	for _, cab := range nux.Cabs() {
		hardware := nux.InspiredBy(cab)
		if strings.Contains(cab.Category, "Acoustic") {
			continue
		}
		if class := cookbook.CabClass(cab.Name, hardware); class == "" {
			t.Errorf("%s: %q states no speaker configuration", cab.Name, hardware)
		}
		isBass := strings.Contains(cab.Category, "Bass")
		if got := cookbook.IsBassCab(hardware); got != isBass {
			t.Errorf("%s: IsBassCab(%q) = %v, want %v", cab.Name, hardware, got, isBass)
		}
	}
}

func TestEffectsAreAttributedAsNUXNamesThem(t *testing.T) {
	// given the effect heads (when a pedal is asked what it stands for), then
	// it is the pedal NUX's model list names, not the one the MG-30 list had
	want := map[string]string{
		"T Screamer": "Ibanez TS9",
		"6-Band":     "Boss GE-6",
		"Damp":       "Neunaber Wet",
		"ST Singer":  "NUX Steel Singer",
	}
	for model, hardware := range want {
		fx, ok := nux.EffectByName(model)
		if !ok {
			t.Fatalf("%s not in catalog", model)
		}
		if got := nux.InspiredBy(fx); got != hardware {
			t.Errorf("%s inspired by %q, want %q", model, got, hardware)
		}
	}
}

func TestEveryGuitarAmpStatesItsGainClass(t *testing.T) {
	// given the amp head (when each model's gain class is read), then every
	// guitar amp states one and nothing else does: a bass amp or an acoustic
	// preamp is not a guitar gain stage
	for _, amp := range nux.Amps() {
		want := amp.Category == "Guitar"
		if stated := amp.Gain != ""; stated != want {
			t.Errorf("%s (%s): gain %q, want a class stated: %v", amp.Name, amp.Category, amp.Gain, want)
		}
	}
}

func TestAnAmpCarriesTheGainClassTheCatalogStates(t *testing.T) {
	// given the amp head (when a model's class is read), then it is the class
	// the catalogs state, with the Mighty's own list of its hidden amps winning
	// where the MG-30's differs
	want := map[string]string{
		"Jazz Clean": "clean",
		"Plexi 100":  "crunch",
		"Brit 800":   "highgain",
		"Budda":      "clean",
	}
	for model, class := range want {
		amp, ok := nux.EffectByName(model)
		if !ok {
			t.Fatalf("%s not in catalog", model)
		}
		if amp.Gain != class {
			t.Errorf("%s gain = %q, want %q", model, amp.Gain, class)
		}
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

func TestModelRegistryNamesTheMightyUnits(t *testing.T) {
	// given the model registry (when), then every unit is listed with its own
	// file exchange and the plug pro is the default
	names := nux.Models()
	if len(names) != 3 {
		t.Fatalf("models = %v, want the Plug Pro, the Space and the Mighty 40 MKII", names)
	}
	if nux.Default().Name != "mightyplugpro" {
		t.Fatalf("default = %q, want mightyplugpro", nux.Default().Name)
	}
	if m, ok := nux.ModelByName("NUX Mighty Space"); !ok || m.FileExt != ".mspatch" {
		t.Fatalf("Space = %+v (ok=%v)", m, ok)
	}
	if m, ok := nux.ModelByName("NUX Mighty 40 MKII"); !ok || m.QRID == 0 {
		t.Fatalf("Mighty 40 MKII = %+v (ok=%v), want the QR unit", m, ok)
	}
}
