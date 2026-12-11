package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/recipes"
)

// Harvesting closes the loop a player cares about: a tone they already play
// becomes an entry they can ask for by name and write onto another device.
func TestAHarvestedPresetTravelsToAnotherDevice(t *testing.T) {
	dir := t.TempDir()

	written, err := runCLIOutput("configure", "--device", "gigboard", "--gain", "crunch",
		"--echo", "in tempo", "--division", "dotted eighth", "--bpm", "96",
		"--name", "Bedroom Crunch", "--out", dir)
	if err != nil {
		t.Fatalf("configure: %v", err)
	}
	report := decodeSketchReport(t, written)
	library := filepath.Join(dir, "mine.json")

	harvested, err := runCLIOutput("recipe", "harvest", report.DeviceFile,
		"--name", "Bedroom Crunch", "--tag", "mine", "--out", library)
	if err != nil {
		t.Fatalf("harvest: %v", err)
	}
	if !strings.Contains(harvested, library) {
		t.Fatalf("the harvest should say which library it wrote:\n%s", harvested)
	}

	entries, err := recipes.LoadFile(library)
	if err != nil {
		t.Fatalf("read the harvested library: %v", err)
	}
	delay := harvestedDelay(t, entries[0])
	if got := delay.Params[recipe.ParamTimeMS]; got != 469 {
		t.Fatalf("a dotted eighth at 96 bpm is 469 ms, harvested %g", got)
	}

	outDir := filepath.Join(dir, "gp200")
	applied, err := runCLIOutput("recipe", "apply", "Bedroom Crunch", "--library", library,
		"--device", "gp200", "--out", outDir)
	if err != nil {
		t.Fatalf("apply the harvested entry: %v\n%s", err, applied)
	}
	appliedReport := decodeSketchReport(t, applied)
	preset := readPreset(t, appliedReport.Intermediate)
	if got := valueOf(t, preset, "time"); got != 469 {
		t.Errorf("the harvested echo should reach the GP-200, got %g ms", got)
	}
}

// harvestedDelay returns the delay ingredient of a harvested entry.
func harvestedDelay(t *testing.T, entry recipes.Entry) recipe.Ingredient {
	t.Helper()
	for _, ingredient := range entry.Recipe.Ingredients {
		if ingredient.Tag == "delay" {
			return ingredient
		}
	}
	t.Fatalf("the harvested entry names no echo: %+v", entry.Recipe.Ingredients)
	return recipe.Ingredient{}
}

// TestHarvestingTwiceKeepsOneEntry: harvesting the same preset again updates the
// entry instead of piling duplicates onto the shelf.
func TestHarvestingTwiceKeepsOneEntry(t *testing.T) {
	dir := t.TempDir()

	written, err := runCLIOutput("configure", "--device", "gigboard", "--gain", "clean",
		"--name", "Twice", "--out", dir)
	if err != nil {
		t.Fatalf("configure: %v", err)
	}
	report := decodeSketchReport(t, written)
	library := filepath.Join(dir, "mine.json")

	for i := 0; i < 2; i++ {
		if _, err := runCLIOutput("recipe", "harvest", report.DeviceFile, "--out", library); err != nil {
			t.Fatalf("harvest %d: %v", i+1, err)
		}
	}

	entries, err := recipes.LoadFile(library)
	if err != nil {
		t.Fatalf("read the library: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("harvesting one preset twice should leave one entry, got %d", len(entries))
	}
}

// TestHarvestPrintsTheEntryWithoutALibrary: looking before keeping is a step, so
// no file has to be named to see what a preset turns into.
func TestHarvestPrintsTheEntryWithoutALibrary(t *testing.T) {
	dir := t.TempDir()

	written, err := runCLIOutput("configure", "--device", "gigboard", "--gain", "edge",
		"--name", "Look First", "--out", dir)
	if err != nil {
		t.Fatalf("configure: %v", err)
	}
	report := decodeSketchReport(t, written)

	out, err := runCLIOutput("recipe", "harvest", report.DeviceFile)
	if err != nil {
		t.Fatalf("harvest: %v", err)
	}
	var entry recipes.Entry
	if err := json.Unmarshal([]byte(out), &entry); err != nil {
		t.Fatalf("the harvest should print an entry: %v\n%s", err, out)
	}
	if entry.Recipe.GainClass != "edge" {
		t.Errorf("the preset was dialled at the edge of breakup, harvested %q", entry.Recipe.GainClass)
	}
	if entry.Version != recipes.CurrentVersion {
		t.Errorf("a harvested entry carries the library version, got %d", entry.Version)
	}
}

// TestAMooerFileIsFiledAgainstTheUnitItNames: the Mooer family names several
// units with their own catalogs, so a harvest reads the model off the file rather
// than filing every .mo as the same device.
func TestAMooerFileIsFiledAgainstTheUnitItNames(t *testing.T) {
	dir := t.TempDir()
	library := filepath.Join(dir, "harvested.json")

	if _, err := runCLIOutput("recipe", "harvest", "../internal/mooer/testdata/ge200-lead.mo",
		"--name", "Lead", "--out", library); err != nil {
		t.Fatalf("harvest a GE200 preset: %v", err)
	}

	entries, err := recipes.LoadFile(library)
	if err != nil {
		t.Fatalf("read the harvested library: %v", err)
	}
	if !strings.Contains(entries[0].Note, "Mooer GE200 preset") {
		t.Errorf("a GE200 file is a GE200 preset, filed as %q", entries[0].Note)
	}
}

// TestHarvestNamesADirectoryWhereALibraryFileBelongs: out is a library file for
// harvest, unlike every command whose out is a directory, so the mistake is
// worth naming rather than reading as "is a directory".
func TestHarvestNamesADirectoryWhereALibraryFileBelongs(t *testing.T) {
	dir := t.TempDir()
	preset := gp200Preset(t, dir)

	err := runCLI("recipe", "harvest", preset, "--out", dir)
	if err == nil {
		t.Fatal("harvest accepted a directory as its library file")
	}
	if !strings.Contains(err.Error(), "library file") {
		t.Fatalf("error %q does not say what out names", err)
	}
}

// TestARecipeNameWithSpacesDoesNotNeedQuotes: every recipe in the shelf is named
// in two or three words, and a person types them as they read them.
func TestARecipeNameWithSpacesDoesNotNeedQuotes(t *testing.T) {
	dir := t.TempDir()

	if err := runCLI("recipe", "apply", "Classic", "Crunch", "--device", "ge150pro", "--out", dir); err != nil {
		t.Fatalf("apply a two-word recipe name: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "Classic Crunch.ir.json")); err != nil {
		t.Fatalf("no draft in %s: %v", dir, err)
	}
}

// TestAMissedRecipeNameSaysHowToFindOne: a name that is not there is either a typo
// or an idea the shelf has never had, and the refusal names both ways forward.
func TestAMissedRecipeNameSaysHowToFindOne(t *testing.T) {
	err := runCLI("recipe", "apply", "Classical", "Crunch", "--device", "ge150pro")
	if err == nil {
		t.Fatal("a name the shelf does not have should be refused")
	}
	for _, want := range []string{"Classical Crunch", "recipe search", "recipe list"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}
