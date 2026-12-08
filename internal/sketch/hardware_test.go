package sketch

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
)

// ampOf is the amp a draft rested on.
func ampOf(t *testing.T, result Result) string {
	t.Helper()
	for _, block := range result.Preset.Blocks() {
		if block.Role == "amp" || block.Role == "bassamp" {
			return block.Model
		}
	}
	t.Fatalf("the draft has no amp: %+v", result.Preset)
	return ""
}

// TestAHarvestedAmpLandsOnTheHardwareItStandsFor: a recipe harvested off another
// device names the hardware in its amp, and a target that has the same hardware
// offers it rather than the first amp whose class matches or its first amp. That
// is what lets a preset cross between devices whose catalogs tag differently.
func TestAHarvestedAmpLandsOnTheHardwareItStandsFor(t *testing.T) {
	harvested := recipe.Recipe{
		Instrument: "guitar",
		GainClass:  "unknown",
		Ingredients: []recipe.Ingredient{{
			Kind:       "amp",
			Tag:        "unknown",
			Name:       "UK 50JP",
			Ref:        "Marshall® JMP50 (Jumper normal to Channel 2)",
			Reason:     "harvested",
			Confidence: 1,
		}},
	}

	result, err := FromRecipe(harvested, nil, "thr", "Plexi")
	if err != nil {
		t.Fatalf("draft a harvested amp: %v", err)
	}

	if got := ampOf(t, result); got != "LEAD CLASSIC" {
		t.Errorf("the THR-II's Marshall Plexi stands for the same hardware, drafted %q", got)
	}
	if !notesMention(result.Notes, "stands for the same hardware") {
		t.Errorf("the draft should say why it chose that amp, got %v", result.Notes)
	}
}

// TestAHarvestedEffectLandsOnTheHardwareItStandsFor: the same rule carries an
// effect whose class the recipe does not know.
func TestAHarvestedEffectLandsOnTheHardwareItStandsFor(t *testing.T) {
	harvested := recipe.Recipe{
		Instrument: "guitar",
		GainClass:  "crunch",
		Ingredients: []recipe.Ingredient{
			{Kind: "amp", Tag: "crunch", Reason: "harvested", Confidence: 1},
			{Kind: "fx", Tag: "", Name: "Noise Gate", Ref: "Noise Gate", Reason: "harvested", Confidence: 1},
		},
	}

	result, err := FromRecipe(harvested, nil, "thr", "Gated")
	if err != nil {
		t.Fatalf("draft a harvested noise gate: %v", err)
	}

	if !notesMention(result.Notes, "Noise Gate plays on") {
		t.Errorf("the gate should travel by name, got %v", result.Notes)
	}
}

// TestAnEffectNoDeviceModelsIsNamedAsWhatItWas: a block nobody classified is
// reported by the model it came from, not as an empty class.
func TestAnEffectNoDeviceModelsIsNamedAsWhatItWas(t *testing.T) {
	harvested := recipe.Recipe{
		Instrument: "guitar",
		GainClass:  "crunch",
		Ingredients: []recipe.Ingredient{
			{Kind: "amp", Tag: "crunch", Reason: "harvested", Confidence: 1},
			{Kind: "fx", Tag: "", Name: "Guitar EQ 2", Reason: "harvested", Confidence: 1},
		},
	}

	result, err := FromRecipe(harvested, nil, "thr", "Equalled")
	if err != nil {
		t.Fatalf("draft a recipe with an unknown effect: %v", err)
	}

	if !notesMention(result.Notes, "has nothing for Guitar EQ 2, so it is left out") {
		t.Errorf("the note should name the block that was dropped, got %v", result.Notes)
	}
}

// notesMention reports whether any note says this.
func notesMention(notes []string, text string) bool {
	for _, note := range notes {
		if strings.Contains(note, text) {
			return true
		}
	}
	return false
}
