package ingredients

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
)

// TestAGP200AmpBorrowsTheClassOfTheHardwareItStandsFor: the GP-200's own catalog
// names the hardware ("UK 800": Marshall JCM800) but never says how hard it
// drives, so without another catalog's answer a GP-200 amp carries no gain class
// at all and cannot answer a request for a crunch amp.
func TestAGP200AmpBorrowsTheClassOfTheHardwareItStandsFor(t *testing.T) {
	amp, ok := gp200AmpNamed("UK 800")
	if !ok {
		t.Fatal("the GP-200 catalog has no UK 800")
	}
	switch gain := cookbook.GainOf(amp.Tags); gain {
	case "crunch", "highgain":
	default:
		t.Fatalf("UK 800 (Marshall JCM800) carries gain %q, want the class another catalog states", gain)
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
