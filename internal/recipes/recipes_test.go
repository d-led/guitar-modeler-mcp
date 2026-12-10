package recipes

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

func TestTheShippedLibraryLoads(t *testing.T) {
	entries, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(entries) < 5 {
		t.Fatalf("the library holds %d recipes, want a shelf to search", len(entries))
	}
	for _, entry := range entries {
		if entry.Note == "" {
			t.Fatalf("%q has no note: a starting point has to say where its numbers come from", entry.Name)
		}
	}
}

// Searching is by what a person knows: a word about the music, the instrument or
// the gain, and the name when they already know it.
func TestFindMatchesWhatAPersonWouldType(t *testing.T) {
	entries, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	for _, tc := range []struct {
		words []string
		want  string
	}{
		{[]string{"bass"}, "Bass Foundation"},
		{[]string{"metal"}, "High Gain Lead"},
		{[]string{"ambient"}, "Ambient Wash"},
		{[]string{"high", "gain"}, "High Gain Lead"},
		{[]string{"lead"}, "High Gain Lead"},
	} {
		got := Find(entries, tc.words)
		if len(got) == 0 {
			t.Fatalf("Find(%v) found nothing, want %q", tc.words, tc.want)
		}
		found := false
		for _, entry := range got {
			if entry.Name == tc.want {
				found = true
			}
		}
		if !found {
			t.Fatalf("Find(%v) = %v, want %q among them", tc.words, names(got), tc.want)
		}
	}

	if got := Find(entries, []string{"no-such-tone-anywhere"}); len(got) != 0 {
		t.Fatalf("Find found %v for a word no entry has", names(got))
	}
	if got := Find(entries, nil); len(got) != len(entries) {
		t.Fatalf("Find(nil) = %d entries, want the whole library", len(got))
	}
}

func TestAnEntryOfAnotherVersionIsRefused(t *testing.T) {
	entry := Entry{Name: "Later", Version: CurrentVersion + 1}
	if err := entry.validate(); err == nil || !strings.Contains(err.Error(), "version") {
		t.Fatalf("validate = %v, want a version error", err)
	}
}

func TestAnEntryWithoutAnAmpIsRefused(t *testing.T) {
	entry := Entry{
		Name: "Drifting", Version: CurrentVersion,
		Recipe: recipe.Recipe{GainClass: "clean", Instrument: "guitar"},
	}
	if err := entry.validate(); err == nil || !strings.Contains(err.Error(), "amp") {
		t.Fatalf("validate = %v, want a missing-amp error", err)
	}
}

func names(entries []Entry) []string {
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry.Name)
	}
	return out
}

// A library entry drafts a preset with no recording at all: its tags choose the
// models and the numbers it carries reach the knobs.
func TestARecipeDraftsWithoutARecording(t *testing.T) {
	entries, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	entry, ok := Get(entries, "High Gain Lead")
	if !ok {
		t.Fatal("the library lost its High Gain Lead")
	}

	result, err := Draft(entry, nil, "gigboard", "")
	if err != nil {
		t.Fatalf("Draft: %v", err)
	}

	if result.Preset.Name != entry.Name {
		t.Fatalf("preset name = %q, want the recipe's own", result.Preset.Name)
	}
	delay := blockWithIngredient(t, result.Preset.Blocks(), "delay")
	wantKnob(t, delay, "time", 380)
	if !notesSay(result.Notes, "no recording to set the tone from") {
		t.Fatalf("notes = %v, want the missing front panel explained", result.Notes)
	}
}

// A recording, when given, sets the front-panel knobs and the recipe supplies
// the chain: no note about a missing panel then.
func TestARecipeTakesTheToneFromARecording(t *testing.T) {
	entries, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	entry, _ := Get(entries, "Classic Crunch")
	profile := audio.Profile{
		Instrument: audio.Instrument{Class: "guitar"},
		Gain:       audio.Gain{HarmonicRichnessDB: audio.Measured(10, 1)},
		Tone: audio.Tone{OctaveBandsDB: [8]audio.Measurement{
			audio.Measured(0, 1), audio.Measured(-2, 1), audio.Measured(-6, 1), audio.Measured(-8, 1),
			audio.Measured(-10, 1), audio.Measured(-12, 1), audio.Measured(-15, 1), audio.Measured(-18, 1),
		}},
	}

	result, err := Draft(entry, &profile, "gigboard", "")
	if err != nil {
		t.Fatalf("Draft: %v", err)
	}

	if notesSay(result.Notes, "no recording to set the tone from") {
		t.Fatalf("notes = %v, want no complaint about a panel the recording set", result.Notes)
	}
	amp := blockWithIngredient(t, result.Preset.Blocks(), "crunch")
	if len(amp.Params) == 0 {
		t.Fatalf("amp %q has no knobs set from the recording", amp.Model)
	}
}

func blockWithIngredient(t *testing.T, blocks []xchange.Block, ingredient string) xchange.Block {
	t.Helper()
	for _, block := range blocks {
		if block.Hint != nil && block.Hint.Ingredient == ingredient {
			return block
		}
	}
	t.Fatalf("no %q block among %d blocks", ingredient, len(blocks))
	return xchange.Block{}
}

func wantKnob(t *testing.T, block xchange.Block, canonical string, value float64) {
	t.Helper()
	for _, param := range block.Params {
		if param.Canonical == canonical {
			if param.Value != value {
				t.Fatalf("%s %s = %g, want %g", block.Model, canonical, param.Value, value)
			}
			return
		}
	}
	t.Fatalf("%s sets no %s knob, only %+v", block.Model, canonical, block.Params)
}

func notesSay(notes []string, text string) bool {
	for _, note := range notes {
		if strings.Contains(note, text) {
			return true
		}
	}
	return false
}

// TestALibraryReadFailureNamesTheFileOnce: the operating system's message already
// names the file, and repeating it reads as two different ones.
func TestALibraryReadFailureNamesTheFileOnce(t *testing.T) {
	dir := t.TempDir()

	_, err := LoadFile(dir)
	if err == nil {
		t.Fatal("a directory read as a library")
	}
	if got := strings.Count(err.Error(), dir); got != 1 {
		t.Fatalf("error %q names the path %d times", err, got)
	}
}
