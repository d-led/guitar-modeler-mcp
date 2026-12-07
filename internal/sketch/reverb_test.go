package sketch

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// TestTheMeasuredTailChoosesTheSpace: a device names its reverbs after spaces,
// and the length of the tail is what decides which one the recording was in.
// Catalog order must not decide it, or every take gets the same plate.
func TestTheMeasuredTailChoosesTheSpace(t *testing.T) {
	takes := []struct {
		seconds float64
		space   string
	}{
		{0.9, "Room"},
		{1.8, "Plate"},
		{3.2, "Hall"},
	}

	for _, take := range takes {
		rec := recipe.Recipe{GainClass: "clean", Instrument: "guitar", Ingredients: []recipe.Ingredient{
			{Kind: "amp", Tag: "clean", Confidence: 1},
			{Kind: "fx", Tag: "reverb", Confidence: 1,
				Params: map[string]float64{recipe.ParamRT60S: take.seconds}},
		}}

		result, err := FromRecipe(rec, nil, "thr", "Take")
		if err != nil {
			t.Fatalf("FromRecipe at %.1f s: %v", take.seconds, err)
		}
		if reverb := blockOfRole(t, result.Preset.Blocks(), xchange.RoleFX); reverb.Model != take.space {
			t.Errorf("a %.1f s tail landed on %q, want %q", take.seconds, reverb.Model, take.space)
		}
	}
}
