package recipes

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// presetOf builds a serial preset of the blocks given, the way every device
// writes one, so a harvest test talks about a chain rather than about a graph.
func presetOf(name string, blocks ...xchange.Block) xchange.Preset {
	chain, at := xchange.NewChain()
	for _, block := range blocks {
		at = chain.Block(at, block)
	}
	return xchange.Preset{
		Version: xchange.CurrentVersion,
		Name:    name,
		Source:  "gigboard",
		Graph:   chain.Graph(at),
	}
}

// ingredientByTag returns the harvested ingredient with this tag.
func ingredientByTag(t *testing.T, r recipe.Recipe, tag string) recipe.Ingredient {
	t.Helper()
	for _, ingredient := range r.Ingredients {
		if ingredient.Tag == tag {
			return ingredient
		}
	}
	t.Fatalf("the harvested recipe names no %s: %+v", tag, r.Ingredients)
	return recipe.Ingredient{}
}

// TestHarvestingAPresetKeepsWhatItPlays: the chain, the gain class from the
// amp's own tags, and the numbers in the units the recipe speaks - including a
// percentage turned back into decibels.
func TestHarvestingAPresetKeepsWhatItPlays(t *testing.T) {
	preset := presetOf("Bedroom Crunch",
		xchange.Block{Model: "AIR Delay", Role: xchange.RoleFX, Enabled: true, Params: []xchange.Param{
			{Name: "Delay", Canonical: "time", Unit: xchange.UnitMillisecond, Value: 469},
			{Name: "Feedback", Canonical: "feedback", Unit: xchange.UnitPercent, Value: 50},
			{Name: "Mix", Canonical: "mix", Unit: xchange.UnitPercent, Value: 50},
		}},
		xchange.Block{Model: "11 EPB II Crunch", Role: xchange.RoleAmp, Enabled: true},
	)

	entry, err := Harvest(preset, "gigboard", "Bedroom Crunch")
	if err != nil {
		t.Fatalf("harvest a plain crunch preset: %v", err)
	}

	if entry.Recipe.GainClass != "crunch" {
		t.Errorf("the amp's own tags say crunch, got %q", entry.Recipe.GainClass)
	}
	delay := ingredientByTag(t, entry.Recipe, "delay")
	if got := delay.Params[recipe.ParamTimeMS]; got != 469 {
		t.Errorf("the preset stores 469 ms between repeats, harvested %g", got)
	}
	if got := delay.Params[recipe.ParamFeedbackDB]; got != -6.02 {
		t.Errorf("half the signal back is -6.02 dB per repeat, harvested %g", got)
	}
	if !strings.Contains(entry.Note, "gigboard") {
		t.Errorf("the note should say where the recipe came from, got %q", entry.Note)
	}
}

// TestAHarvestedReverbReadsAsATailInSeconds: a reverb's time is a tail, so it is
// named as one whether the device stores it in seconds or milliseconds.
func TestAHarvestedReverbReadsAsATailInSeconds(t *testing.T) {
	preset := presetOf("Room Crunch",
		xchange.Block{Model: "11 EPB II Crunch", Role: xchange.RoleAmp, Enabled: true},
		xchange.Block{Model: "AIR Reverb", Role: xchange.RoleFX, Enabled: true, Params: []xchange.Param{
			{Name: "Time", Canonical: "time", Unit: xchange.UnitSecond, Value: 1.6},
		}},
	)

	entry, err := Harvest(preset, "gigboard", "Room Crunch")
	if err != nil {
		t.Fatalf("harvest a preset with a room: %v", err)
	}

	if got := ingredientByTag(t, entry.Recipe, "reverb").Params[recipe.ParamRT60S]; got != 1.6 {
		t.Errorf("the room rings for 1.6 s, harvested %g", got)
	}
}

// TestHarvestingAPresetWithNoTaggedAmpSaysSo: a chain whose amp the catalog
// cannot place is not a recipe, and the error says which block.
func TestHarvestingAPresetWithNoTaggedAmpSaysSo(t *testing.T) {
	preset := presetOf("Mystery", xchange.Block{Model: "Some Amp", Role: xchange.RoleAmp, Enabled: true})

	_, err := Harvest(preset, "gigboard", "Mystery")
	if err == nil {
		t.Fatal("an amp nobody can tag is not a recipe")
	}
	if !strings.Contains(err.Error(), "Mystery") {
		t.Errorf("the error should name the preset, got %q", err)
	}
}

// TestAHarvestedEntryDraftsLikeAnyOther: what a person plays comes back out as a
// preset on another device.
func TestAHarvestedEntryDraftsLikeAnyOther(t *testing.T) {
	preset := presetOf("Bedroom Crunch",
		xchange.Block{Model: "11 EPB II Crunch", Role: xchange.RoleAmp, Enabled: true})
	entry, err := Harvest(preset, "gigboard", "Bedroom Crunch")
	if err != nil {
		t.Fatalf("harvest: %v", err)
	}

	drafted, err := Draft(entry, nil, "gp200", "")
	if err != nil {
		t.Fatalf("a harvested entry should draft for another device: %v", err)
	}
	if len(drafted.Preset.Blocks()) == 0 {
		t.Fatal("the draft has no blocks")
	}
}

// TestALibraryFileRoundTrips: what harvest writes is what the shelf reads.
func TestALibraryFileRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mine.json")
	preset := presetOf("Bedroom Crunch",
		xchange.Block{Model: "11 EPB II Crunch", Role: xchange.RoleAmp, Enabled: true})
	entry, err := Harvest(preset, "gigboard", "Bedroom Crunch")
	if err != nil {
		t.Fatalf("harvest: %v", err)
	}

	if err := SaveFile(path, []Entry{entry}); err != nil {
		t.Fatalf("save the library: %v", err)
	}
	shelf, err := Shelf([]string{path})
	if err != nil {
		t.Fatalf("read the shelf back: %v", err)
	}

	found, ok := Get(shelf, "bedroom crunch")
	if !ok {
		t.Fatalf("the harvested entry is not on the shelf: %+v", shelf)
	}
	if found.Recipe.GainClass != "crunch" {
		t.Errorf("the shelf gave back %q, want the harvested crunch", found.Recipe.GainClass)
	}
}

// TestAPersonsOwnRecipeWinsOverOurs: a harvested tone with a shipped name is the
// one a person means.
func TestAPersonsOwnRecipeWinsOverOurs(t *testing.T) {
	mine := Entry{Name: "Classic Crunch", Version: CurrentVersion, Note: "mine"}
	shipped := Entry{Name: "Classic Crunch", Version: CurrentVersion, Note: "shipped"}

	merged := Merge([]Entry{shipped}, []Entry{mine})
	if len(merged) != 1 {
		t.Fatalf("one name is one entry, got %d", len(merged))
	}
	if merged[0].Note != "mine" {
		t.Errorf("the later shelf should win, got %q", merged[0].Note)
	}
}
