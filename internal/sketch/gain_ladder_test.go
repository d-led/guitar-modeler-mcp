package sketch

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// TestAGainClassBorrowsTheNearestAmpTheDeviceHas: a device that names clean,
// crunch and high gain has no edge-of-breakup amp, and an edge take belongs on
// the crunch model rather than on the first amp in the catalog.
func TestAGainClassBorrowsTheNearestAmpTheDeviceHas(t *testing.T) {
	edge := recipe.Recipe{GainClass: "edge", Instrument: "guitar", Ingredients: []recipe.Ingredient{
		{Kind: "amp", Tag: "edge", Confidence: 1},
	}}

	result, err := FromRecipe(edge, nil, "thr", "Take")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}
	if amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleAmp); amp.Model != "CRUNCH CLASSIC" {
		t.Errorf("amp = %q, want the crunch model as the nearest edge tone", amp.Model)
	}
	if !noteContains(result.Notes, "the nearest it has") {
		t.Errorf("notes = %v, want the borrowed amp named as borrowed", result.Notes)
	}
}

// TestTheBorrowingSaysWhatItBorrowed: the note has to name both the class that
// was wanted and the model that stood in, or a reader cannot judge the swap.
func TestTheBorrowingSaysWhatItBorrowed(t *testing.T) {
	edge := recipe.Recipe{GainClass: "edge", Instrument: "guitar", Ingredients: []recipe.Ingredient{
		{Kind: "amp", Tag: "edge", Confidence: 1},
	}}

	result, err := FromRecipe(edge, nil, "thr", "Take")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}
	note := ""
	for _, line := range result.Notes {
		if strings.Contains(line, "the nearest it has") {
			note = line
		}
	}
	if !strings.Contains(note, "edge") || !strings.Contains(note, "CRUNCH CLASSIC") {
		t.Errorf("note = %q, want the wanted class and the model that stood in", note)
	}
}
