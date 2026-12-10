package ingredients

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
)

// TestAGP200AmpCarriesTheClassTheManualStates: the device's manual names each
// amp's category - Clean, Drive or Hi Gain - and that is the vendor's own word
// about its own model, so it outranks a class another catalog states for the
// same hardware.
func TestAGP200AmpCarriesTheClassTheManualStates(t *testing.T) {
	want := map[string]string{
		"J-120 CL": "clean",
		"Tweedy":   "clean",
		"UK 800":   "crunch",   // the manual's Drive
		"EV 51":    "highgain", // the manual's Hi Gain
		"Bog RedV": "highgain",
	}
	for name, class := range want {
		amp, ok := gp200AmpNamed(name)
		if !ok {
			t.Fatalf("the GP-200 catalog has no %s", name)
		}
		if gain := cookbook.GainOf(amp.Tags); gain != class {
			t.Errorf("%s carries gain %q, want %q", name, gain, class)
		}
	}
}

// TestAGP200AcousticPreampCarriesNoGainClass: the manual's Acoustic preamps are
// not guitar gain stages, so a clean or crunch request must not land on one.
func TestAGP200AcousticPreampCarriesNoGainClass(t *testing.T) {
	amp, ok := gp200AmpNamed("AC Pre")
	if !ok {
		t.Fatal("the GP-200 catalog has no AC Pre")
	}
	if gain := cookbook.GainOf(amp.Tags); gain != "" {
		t.Errorf("an acoustic preamp carries gain %q, want none", gain)
	}
}

// TestBorrowingAClassNeverInventsOne: a borrow answers only when another
// catalog models the same hardware. One shared word is often just the brand, so
// it is not enough to hand a model a class.
func TestBorrowingAClassNeverInventsOne(t *testing.T) {
	others := [][]cookbook.Ingredient{{
		{Kind: cookbook.KindAmp, Name: "UK 800", Ref: "Marshall JCM800", Tags: []string{"highgain"}},
	}}

	for _, hardware := range []string{
		"Line 6 Elektrik",          // no catalog models it
		"Marshall Valvestate 8100", // shares the make with UK 800, nothing else
	} {
		if character, ok := characterFrom(others, hardware); ok {
			t.Errorf("%s borrowed %q from %q, want no class", hardware, character.Gain, character.Model)
		}
	}
}

// gp200AmpNamed finds one GP-200 amp ingredient by model name.
func gp200AmpNamed(name string) (cookbook.Ingredient, bool) {
	items, err := Lookup("gp200")
	if err != nil {
		return cookbook.Ingredient{}, false
	}
	for _, item := range items {
		if item.Kind == cookbook.KindAmp && item.Name == name {
			return item, true
		}
	}
	return cookbook.Ingredient{}, false
}
