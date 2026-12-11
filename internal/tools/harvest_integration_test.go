package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/recipes"
)

// Harvesting through the tool is how an agent turns a preset a player already
// uses into something the library can hand back by name.
func TestIntegrationRecipeHarvestsAPresetIntoALibrary(t *testing.T) {
	server := newIntegrationServer(t)
	dir := t.TempDir()
	library := filepath.Join(dir, "mine.json")

	sketched := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name": "sketch_preset",
		"arguments": map[string]any{
			"file": writeSketchFixture(t, dir), "target_device": "gigboard", "name": "Harvested",
		},
	}))
	deviceFile := deviceFilePath(t, sketched, dir)

	out := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name": "recipe",
		"arguments": map[string]any{
			"action": "harvest", "preset_file": deviceFile, "name": "My Own Tone", "library": library,
		},
	}))
	mustContain(t, out, `"library"`, "My Own Tone", `"gain_class"`)

	entries, err := recipes.LoadFile(library)
	if err != nil {
		t.Fatalf("read the harvested library: %v", err)
	}
	if len(entries) != 1 || entries[0].Name != "My Own Tone" {
		t.Fatalf("the entry was not kept: %+v", entries)
	}

	listed := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name":      "recipe",
		"arguments": map[string]any{"action": "list", "words": []any{"own"}, "library": []any{library}},
	}))
	mustContain(t, listed, "My Own Tone")
}

// TestIntegrationRecipeHarvestPrintsWithoutALibrary: looking before keeping needs
// no file at all.
func TestIntegrationRecipeHarvestPrintsWithoutALibrary(t *testing.T) {
	server := newIntegrationServer(t)
	dir := t.TempDir()

	sketched := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name": "sketch_preset",
		"arguments": map[string]any{
			"file": writeSketchFixture(t, dir), "target_device": "gigboard", "name": "Look",
		},
	}))
	deviceFile := deviceFilePath(t, sketched, dir)

	out := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name":      "recipe",
		"arguments": map[string]any{"action": "harvest", "preset_file": deviceFile},
	}))

	mustContain(t, out, `"note"`, "Harvested from", `"version"`)
	if _, err := os.Stat(filepath.Join(dir, "Look.json")); err == nil {
		t.Fatal("harvest without a library should write no file")
	}
}

// TestIntegrationHarvestFilesAMooerPresetAgainstItsUnit: the tool and the CLI read
// the same rule, so an agent harvesting a .mo gets the entry the unit's own catalog
// gives it rather than the family default's.
func TestIntegrationHarvestFilesAMooerPresetAgainstItsUnit(t *testing.T) {
	server := newIntegrationServer(t)
	library := filepath.Join(t.TempDir(), "mooer.json")

	out := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name": "recipe",
		"arguments": map[string]any{
			"action": "harvest", "preset_file": "../../internal/mooer/testdata/ge200-lead.mo",
			"name": "Mooer Lead", "library": library,
		},
	}))
	mustContain(t, out, "Mooer GE200 preset")

	entries, err := recipes.LoadFile(library)
	if err != nil {
		t.Fatalf("read the harvested library: %v", err)
	}
	if !strings.Contains(entries[0].Note, "Mooer GE200 preset") {
		t.Errorf("a GE200 file is a GE200 preset, filed as %q", entries[0].Note)
	}
}

// TestIntegrationHarvestKeepsTheTagsGiven: a tag a caller adds is how the shelf
// becomes searchable by their own words, so it has to survive the harvest.
func TestIntegrationHarvestKeepsTheTagsGiven(t *testing.T) {
	server := newIntegrationServer(t)
	library := filepath.Join(t.TempDir(), "tagged.json")

	resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name": "recipe",
		"arguments": map[string]any{
			"action": "harvest", "preset_file": "../../internal/mooer/testdata/ge200-lead.mo",
			"name": "Tagged", "tags": []any{"mine", "stage"}, "library": library,
		},
	}))

	entries, err := recipes.LoadFile(library)
	if err != nil {
		t.Fatalf("read the harvested library: %v", err)
	}
	mustContain(t, strings.Join(entries[0].Tags, " "), "mine", "stage")
}

// TestIntegrationApplyWithoutANameSaysWhatIsMissing: applying a recipe needs a
// name, and a bare "" in the answer reads as a recipe called nothing. The tool
// names the argument and both ways to find one.
func TestIntegrationApplyWithoutANameSaysWhatIsMissing(t *testing.T) {
	server := newIntegrationServer(t)

	out := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name": "recipe", "arguments": map[string]any{"action": "apply"},
	}))
	for _, want := range []string{"name is required", "action=search", "action=list"} {
		if !strings.Contains(out, want) {
			t.Errorf("answer %q does not mention %q", out, want)
		}
	}
}

// TestIntegrationAMissedRecipePointsAtSearch: a name the shelf does not have is a
// typo or an idea it has never had, and the tool says where to look.
func TestIntegrationAMissedRecipePointsAtSearch(t *testing.T) {
	server := newIntegrationServer(t)

	out := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name": "recipe", "arguments": map[string]any{"action": "apply", "name": "Classical Crunch"},
	}))
	if !strings.Contains(out, "Classical Crunch") || !strings.Contains(out, "action=search") {
		t.Fatalf("answer %q does not name the miss and the way to find one", out)
	}
}
