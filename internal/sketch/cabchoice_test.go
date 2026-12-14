package sketch

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// TestADraftsCabinetComesFromTheAmpsOwnMake: the Gigboard names both the amp and
// its cabinet by the hardware they stand for, so a draft of a Fender-modeled amp
// takes the cabinet of that amp rather than whichever cabinet the list starts
// with - the catalog's first is a 1x8.
func TestADraftsCabinetComesFromTheAmpsOwnMake(t *testing.T) {
	clean := recipe.Recipe{GainClass: "clean", Instrument: "guitar", Ingredients: []recipe.Ingredient{
		{Kind: cookbook.KindAmp, Tag: "clean", Confidence: 1},
	}}

	result, err := FromRecipe(clean, nil, "gigboard", "Clean", WithAmp("67 Black Duo"))
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}

	if got := cabOf(t, result); got != "2x12 Black Panel Duo" {
		t.Errorf("cab = %q, want the cabinet that stands for the same amp", got)
	}
	if !noteContains(result.Notes, "same make as the amp") {
		t.Errorf("notes = %v, want the cabinet's reason named", result.Notes)
	}
}

// TestACatalogThatNamesNoCabinetMakeStillStandsOneIn: the THR calls its cabinets
// by voicing, so nothing in its list says whose speaker is in the box. The draft
// keeps the catalog's order and says out loud that nobody chose a speaker.
func TestACatalogThatNamesNoCabinetMakeStillStandsOneIn(t *testing.T) {
	clean := recipe.Recipe{GainClass: "clean", Instrument: "guitar", Ingredients: []recipe.Ingredient{
		{Kind: cookbook.KindAmp, Tag: "clean", Confidence: 1},
	}}

	result, err := FromRecipe(clean, nil, "thr", "Clean", WithAmp("CLEAN CLASSIC"))
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}

	if got := cabOf(t, result); got != "British 4x12" {
		t.Errorf("cab = %q, want the catalog's first, since the catalog names no make", got)
	}
	if !noteContains(result.Notes, "the recipe names no cabinet") {
		t.Errorf("notes = %v, want the assumption named", result.Notes)
	}
}

// TestABassDraftLeavesACabinetTheCatalogDoesNotName: the THR's catalog names no
// bass cabinet, and the app's own bass presets leave the cabinet as the device
// sets it, so a draft claims no speaker at all rather than standing a guitar 4x12
// under a bass amp.
func TestABassDraftLeavesACabinetTheCatalogDoesNotName(t *testing.T) {
	bass := recipe.Recipe{GainClass: "bass", Instrument: "bass", Ingredients: []recipe.Ingredient{
		{Kind: cookbook.KindBassAmp, Tag: "bass", Confidence: 1},
	}}

	result, err := FromRecipe(bass, nil, "thr", "Low")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}

	if cabs := blocksOfRole(result.Preset.Blocks(), xchange.RoleCab); len(cabs) != 0 {
		t.Errorf("cabs = %v, want none: the catalog names no bass cabinet", models(cabs))
	}
	if !noteContains(result.Notes, "names no bass cabinet") {
		t.Errorf("notes = %v, want the catalog's silence named", result.Notes)
	}
}
