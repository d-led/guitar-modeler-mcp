package ingredients

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
)

// TestAGP150ProAmpClassesComeFromItsOwnManual: the GE150 Pro / Pro Li manual's
// amp table names each model's channel (CL, OD, DS) and groups the single-voice
// ones by what they are played for, so every model the manual decides carries its
// class in the catalog itself - a request by gain can find one without borrowing.
//
// A hardware both channels of which are classed stays unread: the Triple
// Rectifier arrives as a clean and a distortion model, and a query that names
// only the amplifier does not say which one, so it keeps no class rather than the
// first row's.
func TestAGP150ProAmpClassesComeFromItsOwnManual(t *testing.T) {
	want := map[string]string{
		"Tri Rec DS": "highgain", // the channel in the model's own name
		"J800":       "crunch",   // the manual's classic-rock group
	}
	items, err := Lookup("ge150pro")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	found := map[string]bool{}
	for _, item := range items {
		class, wanted := want[item.Name]
		if !wanted || item.Kind != cookbook.KindAmp {
			continue
		}
		found[item.Name] = true
		if gain := cookbook.GainOf(item.Tags); gain != class {
			t.Errorf("%s carries gain %q, want %q", item.Name, gain, class)
		}
	}
	for name := range want {
		if !found[name] {
			t.Errorf("the GE150 Pro catalog has no %s", name)
		}
	}

	if character, ok := CharacterOf("Mesa Boogie Triple Rectifier"); ok {
		t.Errorf("two classed channels of one amplifier answered %q from %s", character.Gain, character.Model)
	}
}
