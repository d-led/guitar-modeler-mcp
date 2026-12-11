package plan

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

func TestBuildMapsBlocksAndReportsWhatCannotTravel(t *testing.T) {
	// given a Gigboard tone with a known amp, a known cab, a block the target
	// has never heard of, and one knob no GP-200 amp exposes
	preset := gigboardTone()
	amp := preset.Graph.Nodes[1].Block
	amp.Params = append(amp.Params, xchange.Param{
		Name: "Flutter", Canonical: "flutter", Unit: xchange.UnitPercent, Value: 10,
		Raw: xchange.RawValue{Value: 10, Min: 0, Max: 100, Curve: xchange.CurveLinear},
	})

	// when it is planned onto the GP-200
	report, err := Build(preset, "gp200", ingredients.Lookup)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	// then the amp and cab map to real GP-200 models
	ampEntry := entryForBlock(t, report, "82 Lead 800 100W")
	if !ampEntry.Matched || !strings.Contains(ampEntry.Target, "800") {
		t.Fatalf("amp entry = %+v, want a GP-200 JCM800", ampEntry)
	}
	if cab := entryForBlock(t, report, "4x12 Green 25W"); !cab.Matched {
		t.Fatalf("cab entry = %+v, want a GP-200 cabinet", cab)
	}

	// then the block the target lacks is listed, not dropped silently
	unknown := entryForBlock(t, report, "Unobtainium Fuzz")
	if unknown.Matched {
		t.Fatalf("Unobtainium Fuzz should not match: %+v", unknown)
	}
	if report.Coverage >= 1 {
		t.Fatalf("coverage = %g, want below 1 with one unmatched block", report.Coverage)
	}

	// and the knob the target cannot carry is named
	if !contains(ampEntry.Dropped, "flutter") {
		t.Fatalf("dropped = %v, want flutter", ampEntry.Dropped)
	}
	if !contains(ampEntry.Carried, "gain") {
		t.Fatalf("carried = %v, want the gain both amps expose", ampEntry.Carried)
	}
}

func TestBuildRefusesAnUnknownDevice(t *testing.T) {
	if _, err := Build(gigboardTone(), "boss-katana", ingredients.Lookup); err == nil {
		t.Fatal("expected an error for an unknown target device")
	}
}

// A draft from a recording was read off no device, so it has no source catalog:
// its blocks were chosen from the target's own catalog, and that is where they
// must be found again.
func TestADraftPlansOntoItsOwnDevice(t *testing.T) {
	preset := draftTone()
	var asked []string
	catalogs := func(device string) ([]cookbook.Ingredient, error) {
		asked = append(asked, device)
		return ingredients.Lookup(device)
	}

	report, err := Build(preset, "gigboard", catalogs)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if len(asked) != 1 || asked[0] != "gigboard" {
		t.Fatalf("catalogs asked for %v, want only the target: a draft has no source device", asked)
	}
	amp := entryForBlock(t, report, "82 Lead 800 100W")
	if !amp.Matched || amp.Target != "82 Lead 800 100W" {
		t.Fatalf("amp entry = %+v, want the model the draft already named", amp)
	}
	if report.Coverage != 1 {
		t.Fatalf("coverage = %g, want 1: every block of a draft comes from the target catalog", report.Coverage)
	}
}

// TestADraftNamesTheDeviceItWasDrawnFrom: a draft's blocks were chosen from one
// device's catalog, and naming that device is what lets the same draft be planned
// onto another one - "feed the draft to map_preset", as the tool describes it.
func TestADraftNamesTheDeviceItWasDrawnFrom(t *testing.T) {
	preset := draftTone()
	preset.SketchDevice = "gigboard"

	report, err := Build(preset, "gp200", ingredients.Lookup)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	amp := entryForBlock(t, report, "82 Lead 800 100W")
	if !amp.Matched || !strings.Contains(amp.Target, "800") {
		t.Fatalf("amp entry = %+v, want the GP-200's JCM800", amp)
	}
	if report.Coverage != 1 {
		t.Fatalf("coverage = %g, want 1: every block of the draft has a name on the GP-200", report.Coverage)
	}
}

// draftTone is what the sketch writes: blocks named from the target's catalog
// and no source device.
func draftTone() xchange.Preset {
	return xchange.Preset{
		Version: xchange.CurrentVersion,
		Name:    "Draft",
		Source:  xchange.SourceSketch,
		Graph: xchange.Graph{
			Input:  "in",
			Output: "out",
			Nodes: []xchange.Node{
				{ID: "in", Kind: xchange.KindInput},
				{ID: "amp", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "82 Lead 800 100W", Role: xchange.RoleAmp, Enabled: true,
					Params: []xchange.Param{{
						Name: "Gain", Canonical: "gain", Unit: xchange.UnitPercent, Value: 70,
						Raw: xchange.RawValue{Value: 70, Min: 0, Max: 100, Curve: xchange.CurveLinear},
					}},
				}},
				{ID: "cab", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "4x12 Green 25W", Role: xchange.RoleCab, Enabled: true,
				}},
				{ID: "out", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{
				{From: "in", To: "amp"},
				{From: "amp", To: "cab"},
				{From: "cab", To: "out"},
			},
		},
	}
}

// gigboardTone is a serial tone in the neutral form: amp, cab, one effect.
func gigboardTone() xchange.Preset {
	return xchange.Preset{
		Name:   "Tone",
		Source: "gigboard",
		Graph: xchange.Graph{
			Input:  "in",
			Output: "out",
			Nodes: []xchange.Node{
				{ID: "in", Kind: xchange.KindInput},
				{ID: "amp", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "82 Lead 800 100W", Role: xchange.RoleAmp, Enabled: true,
					Params: []xchange.Param{{
						Name: "Gain", Canonical: "gain", Unit: xchange.UnitPercent, Value: 70,
						Raw: xchange.RawValue{Value: 70, Min: 0, Max: 100, Curve: xchange.CurveLinear},
					}},
				}},
				{ID: "cab", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "4x12 Green 25W", Role: xchange.RoleCab, Enabled: true,
				}},
				{ID: "fuzz", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "Unobtainium Fuzz", Role: xchange.RoleFX, Enabled: true,
				}},
				{ID: "out", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{
				{From: "in", To: "amp"},
				{From: "amp", To: "cab"},
				{From: "cab", To: "fuzz"},
				{From: "fuzz", To: "out"},
			},
		},
	}
}

func entryForBlock(t *testing.T, report Report, block string) Entry {
	t.Helper()
	for _, e := range report.Entries {
		if e.Block == block {
			return e
		}
	}
	t.Fatalf("report has no entry for %q: %+v", block, report.Entries)
	return Entry{}
}

func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}
