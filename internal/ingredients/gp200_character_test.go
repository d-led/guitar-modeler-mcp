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

// TestAGP200AmpWithNoKnownHardwareStaysUnclassed: borrowing a class must not
// invent one. A model whose hardware no catalog classes keeps no gain tag.
func TestAGP200AmpWithNoKnownHardwareStaysUnclassed(t *testing.T) {
	amp, ok := gp200AmpNamed("Line 6 Elektrik")
	if !ok {
		t.Skip("the GP-200 catalog has no Line 6 model")
	}
	if gain := cookbook.GainOf(amp.Tags); gain != "" {
		t.Fatalf("a model no catalog classes carries gain %q, want none", gain)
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
