package recipes

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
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
	if !strings.Contains(entry.Note, "HeadRush Gigboard preset") {
		t.Errorf("the note should name the device as a person says it, got %q", entry.Note)
	}
}

// TestACabinetReadsItsSizeFromTheDeviceThatModelsIt: the GP-200 documents its Twin
// cabinet by the amp it was voiced for, so the speaker configuration comes from
// whichever catalog states it.
func TestACabinetReadsItsSizeFromTheDeviceThatModelsIt(t *testing.T) {
	preset := presetOf("Twin",
		xchange.Block{Model: "Dark DLX", BasedOn: "Fender® Deluxe Reverb", Role: xchange.RoleAmp, Enabled: true},
		xchange.Block{Model: "Dark Twin", BasedOn: "Fender® '65 Twin Reverb", Role: xchange.RoleCab, Enabled: true},
	)

	entry, err := Harvest(preset, "gigboard", "Twin")
	if err != nil {
		t.Fatalf("harvest a preset whose cabinet states no size: %v", err)
	}

	cab := ingredientByTag(t, entry.Recipe, "2x12")
	if cab.Name != "Dark Twin" {
		t.Errorf("the cabinet should keep its name, harvested %q", cab.Name)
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

// TestAHarvestedAmpTakesItsClassFromItsHardware: a preset is never refused for
// want of a tag. The block travels by name and by the hardware it stands for, and
// the class comes from whichever catalog states it - here the hardware a Gigboard
// amp models.
func TestAHarvestedAmpTakesItsClassFromItsHardware(t *testing.T) {
	preset := presetOf("Mystery", xchange.Block{
		Model:   "MK IV Purple",
		BasedOn: "Mesa Boogie Mark IV",
		Role:    xchange.RoleAmp,
		Enabled: true,
	})

	entry, err := Harvest(preset, "gigboard", "Mystery")
	if err != nil {
		t.Fatalf("harvest an amp its own catalog does not tag: %v", err)
	}

	if entry.Recipe.GainClass != "highgain" {
		t.Errorf("the Mesa Boogie Mark IV is a high-gain amp, harvested %q", entry.Recipe.GainClass)
	}
	amp := ingredientByTag(t, entry.Recipe, "highgain")
	if amp.Name != "MK IV Purple" || amp.Ref != "Mesa Boogie Mark IV" {
		t.Errorf("the amp should keep its identity, harvested %q standing for %q", amp.Name, amp.Ref)
	}
	// Whichever catalog knows the hardware may state the class; what the reason has
	// to do is say which class it read and who stated it.
	if !strings.Contains(amp.Reason, "highgain") || !strings.Contains(amp.Reason, "states") {
		t.Errorf("the reason should say what stated the class, got %q", amp.Reason)
	}
}

// TestAnAmpNoCatalogCanPlaceKeepsItsIdentity: hardware nothing documents is still
// harvested. The class is named as the thing that could not be read.
func TestAnAmpNoCatalogCanPlaceKeepsItsIdentity(t *testing.T) {
	preset := presetOf("Mystery", xchange.Block{Model: "Some Amp", Role: xchange.RoleAmp, Enabled: true})

	entry, err := Harvest(preset, "gigboard", "Mystery")
	if err != nil {
		t.Fatalf("harvest an amp nobody can place: %v", err)
	}

	amp := ingredientByTag(t, entry.Recipe, "unknown")
	if amp.Name != "Some Amp" {
		t.Errorf("the amp should keep its name, harvested %q", amp.Name)
	}
	if entry.Recipe.GainClass != "unknown" {
		t.Errorf("an unread gain is named as unread, got %q", entry.Recipe.GainClass)
	}
}

// TestHarvestingKeepsTheDial: the front panel a preset was played at is part of
// what a person hears, so it travels with the entry.
func TestHarvestingKeepsTheDial(t *testing.T) {
	preset := presetOf("Dialled",
		xchange.Block{Model: "11 EPB II Crunch", Role: xchange.RoleAmp, Enabled: true, Params: []xchange.Param{
			{Name: "GainA", Canonical: "gain", Unit: xchange.UnitPercent, Value: 72},
			{Name: "Bass", Canonical: "bass", Unit: xchange.UnitPercent, Value: 61},
			{Name: "Mid", Canonical: "mid", Unit: xchange.UnitPercent, Value: 38},
			{Name: "Presence", Canonical: "presence", Unit: xchange.UnitPercent, Value: 44},
		}},
	)

	entry, err := Harvest(preset, "gigboard", "Dialled")
	if err != nil {
		t.Fatalf("harvest: %v", err)
	}

	tone := ingredientByTag(t, entry.Recipe, "crunch").Params
	for name, want := range map[string]float64{recipe.ParamGain: 72, recipe.ParamBass: 61,
		recipe.ParamMid: 38, recipe.ParamPresence: 44} {
		if tone[name] != want {
			t.Errorf("the dial should keep %s = %g, harvested %+v", name, want, tone)
		}
	}
}

// TestAHarvestedDialComesBackOutOfADraft: what was played comes out again, on the
// knobs the target's amp actually has.
func TestAHarvestedDialComesBackOutOfADraft(t *testing.T) {
	preset := presetOf("Dialled",
		xchange.Block{Model: "11 EPB II Crunch", Role: xchange.RoleAmp, Enabled: true, Params: []xchange.Param{
			{Name: "GainA", Canonical: "gain", Unit: xchange.UnitPercent, Value: 72},
			{Name: "Treble", Canonical: "treble", Unit: xchange.UnitPercent, Value: 55},
		}},
	)
	entry, err := Harvest(preset, "gigboard", "Dialled")
	if err != nil {
		t.Fatalf("harvest: %v", err)
	}

	drafted, err := Draft(entry, nil, "gigboard", "")
	if err != nil {
		t.Fatalf("draft the harvested entry: %v", err)
	}
	amp := blockOfRoleFor(t, drafted, xchange.RoleAmp)
	if got := paramValue(amp, "gain"); got != 72 {
		t.Errorf("the harvested gain should come back out, got %g", got)
	}
	if got := paramValue(amp, "treble"); got != 55 {
		t.Errorf("the harvested treble should come back out, got %g", got)
	}
}

// TestAHarvestCarriesTheCabinetAsItsClass: the model name does not survive a
// change of device, but the speakers do, so that is what travels.
func TestAHarvestCarriesTheCabinetAsItsClass(t *testing.T) {
	preset := presetOf("With A Cab",
		xchange.Block{Model: "11 EPB II Crunch", Role: xchange.RoleAmp, Enabled: true},
		xchange.Block{Model: "4x12 65W", Role: xchange.RoleCab, Enabled: true},
	)

	entry, err := Harvest(preset, "gigboard", "With A Cab")
	if err != nil {
		t.Fatalf("harvest: %v", err)
	}

	cab := ingredientByKind(t, entry.Recipe, "cab")
	if cab.Tag != "4x12" {
		t.Errorf("a 4x12 cabinet should travel as 4x12, got %q", cab.Tag)
	}
	for _, line := range entry.Recipe.Uncertain {
		if strings.Contains(line, "cabinet") {
			t.Errorf("nothing about the cabinet is uncertain: %v", entry.Recipe.Uncertain)
		}
	}
}

// TestAHarvestNamesACabinetThatSaysNothing: a model code with no speaker count
// anywhere leaves the draft to the target's own order, and the entry says so.
// "Dark Twin" is the catalog's one such cabinet: its documented text names the
// amp the model emulates, not the cabinet.
func TestAHarvestNamesACabinetThatSaysNothing(t *testing.T) {
	preset := presetOf("Opaque Cab",
		xchange.Block{Model: "Mess4 LD", Role: xchange.RoleAmp, Enabled: true},
		xchange.Block{Model: "Dark Twin", Role: xchange.RoleCab, Enabled: true},
	)

	entry, err := Harvest(preset, "gp200", "Opaque Cab")
	if err != nil {
		t.Fatalf("harvest: %v", err)
	}

	said := false
	for _, line := range entry.Recipe.Uncertain {
		if strings.Contains(line, "Dark Twin") && strings.Contains(line, "speakers") {
			said = true
		}
	}
	if !said {
		t.Fatalf("a cabinet with no speaker count should be named, got %v", entry.Recipe.Uncertain)
	}
}

// ingredientByKind returns the harvested ingredient of a kind.
func ingredientByKind(t *testing.T, r recipe.Recipe, kind string) recipe.Ingredient {
	t.Helper()
	for _, ingredient := range r.Ingredients {
		if ingredient.Kind == kind {
			return ingredient
		}
	}
	t.Fatalf("the harvested recipe names no %s: %+v", kind, r.Ingredients)
	return recipe.Ingredient{}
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

// blockOfRoleFor returns the one block of a role in a drafted preset.
func blockOfRoleFor(t *testing.T, drafted sketch.Result, role xchange.Role) xchange.Block {
	t.Helper()
	for _, block := range drafted.Preset.Blocks() {
		if block.Role == role {
			return block
		}
	}
	t.Fatalf("the draft has no %s block: %+v", role, drafted.Preset.Blocks())
	return xchange.Block{}
}

// paramValue reads a canonical value off a block.
func paramValue(block xchange.Block, canonical string) float64 {
	for _, p := range block.Params {
		if p.Canonical == canonical {
			return p.Value
		}
	}
	return 0
}

// TestAFlangersFeedbackIsResonanceNotARepeatLevel: both knobs are labelled
// feedback, but a delay's is a level in decibels and a flanger's is resonance in
// per cent. Reading the second as the first would invent a repeat the pedal does
// not have.
func TestAFlangersFeedbackIsResonanceNotARepeatLevel(t *testing.T) {
	preset := presetOf("Both",
		xchange.Block{Model: "11 EPB II Crunch", Role: xchange.RoleAmp, Enabled: true},
		xchange.Block{Model: "AIR Flanger", Role: xchange.RoleFX, Enabled: true, Params: []xchange.Param{
			{Name: "Feedback", Canonical: "feedback", Unit: xchange.UnitPercent, Value: 50},
		}},
		xchange.Block{Model: "AIR Delay", Role: xchange.RoleFX, Enabled: true, Params: []xchange.Param{
			{Name: "Feedback", Canonical: "feedback", Unit: xchange.UnitPercent, Value: 50},
		}},
	)

	entry, err := Harvest(preset, "gigboard", "Both")
	if err != nil {
		t.Fatalf("harvest a chain with both knobs: %v", err)
	}

	if got := ingredientByTag(t, entry.Recipe, "flanger").Params[recipe.ParamResonance]; got != 50 {
		t.Errorf("the flanger's feedback is 50 %% resonance, harvested %g", got)
	}
	if got := ingredientByTag(t, entry.Recipe, "delay").Params[recipe.ParamFeedbackDB]; got != -6.02 {
		t.Errorf("half the signal back is -6.02 dB per repeat, harvested %g", got)
	}
}

// TestAMooerAmpIsClassedByItsOwnManual: the GE200's manual names each amp's
// channel, so a harvest reads the class from the device's own catalog instead of
// borrowing one from another device.
func TestAMooerAmpIsClassedByItsOwnManual(t *testing.T) {
	preset := presetOf("Manual",
		xchange.Block{Model: "HT Club DS", BasedOn: "Blackstar HT Stage 100", Role: xchange.RoleAmp, Enabled: true},
	)

	entry, err := Harvest(preset, "ge200", "Manual")
	if err != nil {
		t.Fatalf("harvest a Mooer amp: %v", err)
	}

	if entry.Recipe.GainClass != "highgain" {
		t.Errorf("the HT Stage 100's distortion channel is high gain, harvested %q", entry.Recipe.GainClass)
	}
	amp := ingredientByTag(t, entry.Recipe, "highgain")
	if !strings.Contains(amp.Reason, "whose catalog tags read highgain") {
		t.Errorf("the reason should say the catalog stated it, got %q", amp.Reason)
	}
}
