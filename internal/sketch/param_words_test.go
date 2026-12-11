package sketch

import (
	"math"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// TestAMooerFlangerHasAKnobForAResonance: the MOD module's third slot is the
// flanger's feedback, so a measured resonance has somewhere to land and the draft
// no longer reports it as dropped for want of a knob.
func TestAMooerFlangerHasAKnobForAResonance(t *testing.T) {
	harvested := recipe.Recipe{
		Instrument: "guitar",
		GainClass:  "crunch",
		Ingredients: []recipe.Ingredient{
			{Kind: "amp", Tag: "crunch", Reason: "harvested", Confidence: 1},
			{Kind: "fx", Tag: "flanger", Name: "FLANGER", Ref: "EHX Electric Mistress",
				Reason: "harvested", Confidence: 1,
				Params: map[string]float64{recipe.ParamResonance: 70}},
		},
	}

	result, err := FromRecipe(harvested, nil, "ge200", "Swirl")
	if err != nil {
		t.Fatalf("draft a flanger with a resonance: %v", err)
	}

	flanger := blockWithIngredient(t, result.Preset.Blocks(), "flanger")
	if got := paramValue(flanger, "feedback"); got != 70 {
		t.Fatalf("the flanger's feedback = %g, want the measured 70: %+v", got, flanger.Params)
	}
}

// paramValue is a block's canonical knob, or NaN when the block does not set it.
func paramValue(block xchange.Block, canonical string) float64 {
	for _, param := range block.Params {
		if param.Canonical == canonical {
			return param.Value
		}
	}
	return math.NaN()
}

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
