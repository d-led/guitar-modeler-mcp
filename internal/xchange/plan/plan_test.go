package plan

import (
	"strings"
	"testing"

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
