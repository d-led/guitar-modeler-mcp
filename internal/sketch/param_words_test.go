package sketch

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
)

// TestAFlangerKnobIsNotCalledARepeatLevel: the same knob label means a level on a
// delay and resonance on a modulation effect, and the note about which model took
// the measurement has to say which.
func TestAFlangerKnobIsNotCalledARepeatLevel(t *testing.T) {
	harvested := recipe.Recipe{
		Instrument: "guitar",
		GainClass:  "crunch",
		Ingredients: []recipe.Ingredient{
			{Kind: "amp", Tag: "crunch", Reason: "harvested", Confidence: 1},
			{Kind: "fx", Tag: "flanger", Name: "Jet", Reason: "harvested", Confidence: 1,
				Params: map[string]float64{recipe.ParamResonance: 50, recipe.ParamRateHz: 4}},
		},
	}

	result, err := FromRecipe(harvested, nil, "gigboard", "Swirl")
	if err != nil {
		t.Fatalf("draft a flanger with a resonance: %v", err)
	}

	if !notesMention(result.Notes, "measured resonance") {
		t.Errorf("the note should name the measurement it placed, got %v", result.Notes)
	}
}
