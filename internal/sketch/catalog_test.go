package sketch

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
)

// TestADraftNeedsTheModelItWillBeWrittenFor: the Mooer family names several units
// with different catalogs, so a draft has to be told which one, exactly as the
// writer is. Drafting against the family used to pick one silently, and the
// writer then refused the amp the draft had chosen.
func TestADraftNeedsTheModelItWillBeWrittenFor(t *testing.T) {
	crunch := recipe.Recipe{
		Instrument:  "guitar",
		GainClass:   "crunch",
		Ingredients: []recipe.Ingredient{{Kind: "amp", Tag: "crunch", Reason: "words", Confidence: 1}},
	}

	_, err := FromRecipe(crunch, nil, "mooer", "Family")
	if err == nil {
		t.Fatal("a family that names several models must not draft on its own")
	}
	if !strings.Contains(err.Error(), "model") {
		t.Errorf("the error should ask for the model, got %q", err)
	}
}

// TestADraftOntoANamedModelIsWritten: naming the model is enough, and the file
// the device takes comes out of the same catalog.
func TestADraftOntoANamedModelIsWritten(t *testing.T) {
	crunch := recipe.Recipe{
		Instrument:  "guitar",
		GainClass:   "crunch",
		Ingredients: []recipe.Ingredient{{Kind: "amp", Tag: "crunch", Reason: "words", Confidence: 1}},
	}

	result, err := FromRecipe(crunch, nil, "ge150", "Named")
	if err != nil {
		t.Fatalf("draft onto a named Mooer: %v", err)
	}

	written, err := Write(result, t.TempDir(), "mooer", "ge150", false)
	if err != nil {
		t.Fatalf("write the Mooer preset: %v", err)
	}
	if written.DeviceFile == "" {
		t.Error("the GE150 takes a file, so the draft should leave one")
	}
}
