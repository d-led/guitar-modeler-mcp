package sketch

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
)

// TestABassDraftTakesACabinetOfItsAmpsMake: the Gigboard's catalog names no
// cabinet a "bass cabinet" - its 8x10 stands for an Ampeg SVT by name alone - so
// a bass draft takes the cabinet of the amp's own make rather than the guitar 1x8
// the list starts with.
func TestABassDraftTakesACabinetOfItsAmpsMake(t *testing.T) {
	bass := recipe.Recipe{GainClass: "bass", Instrument: "bass", Ingredients: []recipe.Ingredient{
		{Kind: cookbook.KindBassAmp, Tag: "bass", Confidence: 1},
	}}

	result, err := FromRecipe(bass, nil, "gigboard", "Low")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}

	if got := cabOf(t, result); got != "1x15 Open Back" {
		t.Errorf("cab = %q, want the Ampeg cabinet under the Ampeg-modeled bass amp", got)
	}
	if !noteContains(result.Notes, "names no bass cabinet") {
		t.Errorf("notes = %v, want the fallback named", result.Notes)
	}
}
