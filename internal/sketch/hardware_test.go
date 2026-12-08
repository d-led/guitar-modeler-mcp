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
	if !notesMention(result.Notes, "the nearest by make it has") {
		t.Errorf("one shared word is only the make, and the note should say so, got %v", result.Notes)
	}
}

// TestAnAmpWhoseHardwareMatchesIsNamedAsThatHardware: two shared words name the
// same amp, so the note says so instead of hedging.
func TestAnAmpWhoseHardwareMatchesIsNamedAsThatHardware(t *testing.T) {
	harvested := recipe.Recipe{
		Instrument: "guitar",
		GainClass:  "unknown",
		Ingredients: []recipe.Ingredient{{
			Kind: "amp", Tag: "unknown", Name: "Recto", Ref: "Mesa/Boogie Dual Rectifier",
			Reason: "harvested", Confidence: 1,
		}},
	}

	result, err := FromRecipe(harvested, nil, "thr", "Recto")
	if err != nil {
		t.Fatalf("draft an amp whose hardware a catalog models: %v", err)
	}

	if got := ampOf(t, result); got != "HI GAIN CLASSIC" {
		t.Errorf("the THR-II names the Mesa/Boogie Dual Rectifier, drafted %q", got)
	}
	if !notesMention(result.Notes, "which stands for the same hardware") {
		t.Errorf("the note should claim the hardware it matched, got %v", result.Notes)
	}
}

// cabOf is the cab a draft carried, if it carried one.
func cabOf(t *testing.T, result Result) string {
	t.Helper()
	for _, block := range result.Preset.Blocks() {
		if block.Role == "cab" {
			return block.Model
		}
	}
	t.Fatalf("the draft has no cab: %+v", result.Preset)
	return ""
}

// TestAHarvestedCabLandsOnTheSameSpeaker: a cabinet is more than its speaker
// count, so a draft looks for the speaker that was in the room before the one
// with the right number of drivers.
func TestAHarvestedCabLandsOnTheSameSpeaker(t *testing.T) {
	harvested := recipe.Recipe{
		Instrument: "guitar",
		GainClass:  "crunch",
		Ingredients: []recipe.Ingredient{
			{Kind: "amp", Tag: "crunch", Reason: "harvested", Confidence: 1},
			{Kind: "cab", Tag: "4x10", Name: "Bellman 2",
				Ref: `Fender® '59 Bassman® 4x10" cabinet`, Reason: "harvested", Confidence: 1},
		},
	}

	result, err := FromRecipe(harvested, nil, "gigboard", "Bassman")
	if err != nil {
		t.Fatalf("draft a harvested cabinet: %v", err)
	}

	if got := cabOf(t, result); got != "4x10 Tweed Bass" {
		t.Errorf("the Gigboard's Fender 59 Bassman stands for the same speaker, drafted %q", got)
	}
}

// TestTwoCabinetsSharingOnlyTheirKindAreNotTheSameSpeaker: every cabinet
// description ends in the word cabinet, so that word must not pair a Bassman
// with a Deluxe.
func TestTwoCabinetsSharingOnlyTheirKindAreNotTheSameSpeaker(t *testing.T) {
	harvested := recipe.Recipe{
		Instrument: "guitar",
		GainClass:  "clean",
		Ingredients: []recipe.Ingredient{
			{Kind: "amp", Tag: "clean", Reason: "harvested", Confidence: 1},
			{Kind: "cab", Tag: "2x12", Name: "Some Duo", Ref: "A 2x12 cabinet",
				Reason: "harvested", Confidence: 1},
		},
	}

	result, err := FromRecipe(harvested, nil, "gigboard", "Duo")
	if err != nil {
		t.Fatalf("draft a cabinet nobody can place: %v", err)
	}

	if notesMention(result.Notes, "which stands for the same speaker") {
		t.Errorf("an unplaceable cabinet must not claim a match, got %v", result.Notes)
	}
	if got := cabOf(t, result); got != "2x12 AC Blue" && got != "2x12 B30" && got != "2x12 Black Panel Duo" {
		t.Errorf("the draft should fall back to a 2x12, drafted %q", got)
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

	if !hasFX(result, "Noise Gate") {
		t.Errorf("the gate should travel to the block of the same name, got %v", result.Preset.Blocks())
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

// hasFX reports whether the draft plays an effect on this model.
func hasFX(result Result, model string) bool {
	for _, block := range result.Preset.Blocks() {
		if block.Role == "fx" && strings.EqualFold(block.Model, model) {
			return true
		}
	}
	return false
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

// TestAnEffectIsOnlyClaimedOnMoreThanAWord: "Pure volume control" and "Mooer Pure
// Boost" share the word "pure", which says nothing about the block. A device that
// carries the block under the same name is claimed; a coincidence is not.
func TestAnEffectIsOnlyClaimedOnMoreThanAWord(t *testing.T) {
	harvested := recipe.Recipe{
		Instrument: "guitar",
		GainClass:  "crunch",
		Ingredients: []recipe.Ingredient{
			{Kind: "amp", Tag: "crunch", Reason: "harvested", Confidence: 1},
			{Kind: "fx", Tag: "", Name: "Volume", Ref: "Pure volume control",
				Reason: "harvested", Confidence: 1},
		},
	}

	result, err := FromRecipe(harvested, nil, "ge150", "Quiet")
	if err != nil {
		t.Fatalf("draft a recipe with a volume block: %v", err)
	}

	if hasFX(result, "PURE BOOST") {
		t.Errorf("a volume block is not a boost, drafted %v", result.Preset.Blocks())
	}
	if !notesMention(result.Notes, "has nothing for Volume") {
		t.Errorf("the draft should say the block was left out, got %v", result.Notes)
	}
}
