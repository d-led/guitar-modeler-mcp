package gigboard

import (
	"math"
	"strings"
	"testing"

	device "github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	xgp200 "github.com/d-led/guitar-modeler-mcp/internal/xchange/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/plan"
)

func TestEncodePlacesAGP200ToneOnTheGigboard(t *testing.T) {
	// given a GP-200 preset: JCM800 amp, a Tube Screamer in DST
	preset, _, err := device.BuildPreset(device.Spec{
		Name: "Back Again",
		Amp:  "UK 800",
		FX:   []device.FXSpec{{Slot: "dst", Type: "Green OD", Enabled: true}},
	})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}
	neutral, err := xgp200.Decode(preset)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// when it is planned and encoded for the Gigboard
	report, err := plan.Build(neutral, "gigboard")
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the spec builds a real rig whose amp is the Gigboard JCM800
	builder, err := rig.NewBuilder(catalog.New())
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	file, err := builder.Build(encoded.Spec)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	summary, err := rig.Describe(file)
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	amp := moduleParam(t, summary, "Amp", "Type")
	if !strings.Contains(amp, "800") {
		t.Fatalf("amp = %q, want the Gigboard JCM800", amp)
	}
	if cab := moduleParam(t, summary, "Cab", "CabType"); cab == "" {
		t.Fatal("no cab was placed")
	}
}

func TestEncodeKeepsTwoParallelPaths(t *testing.T) {
	// given a two-path tone that fits SPS-1's sections
	neutral := parallelTone()
	report, err := plan.Build(neutral, "gigboard")
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}

	// when it is encoded
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the rig uses SPS-1 with both paths and the mixer
	if encoded.Spec.Routing != rig.RoutingSPS {
		t.Fatalf("routing = %q, want SPS-1", encoded.Spec.Routing)
	}
	if len(encoded.Spec.PathA) != 1 || len(encoded.Spec.PathB) != 1 {
		t.Fatalf("paths = %d/%d blocks, want 1/1", len(encoded.Spec.PathA), len(encoded.Spec.PathB))
	}
	if got := *encoded.Spec.Para1Level; math.Abs(got-(-8)) > 1e-6 {
		t.Fatalf("path A level = %g dB, want -8", got)
	}
}

func TestEncodeCollapsesAPathTheRigCannotExpress(t *testing.T) {
	// given three parallel branches, which neither SPS-1 nor PS-1 can hold
	neutral := threeBranchTone()
	report, err := plan.Build(neutral, "gigboard")
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}

	// when it is encoded
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the path is flattened, and the collapse is reported rather than hidden
	if encoded.Spec.Routing != "" {
		t.Fatalf("routing = %q, want a serial chain", encoded.Spec.Routing)
	}
	if !containsText(encoded.Lost, "collapsed") {
		t.Fatalf("lost = %v, want the routing collapse named", encoded.Lost)
	}
}

func moduleParam(t *testing.T, s rig.Summary, module, key string) string {
	t.Helper()
	for _, m := range s.Modules {
		if m.Name != module {
			continue
		}
		value, _ := m.Params[key].(string)
		return value
	}
	t.Fatalf("module %q not in the rig", module)
	return ""
}

// parallelTone is a two-path tone with a Gigboard source, so its blocks match
// the target catalog directly.
func parallelTone() xchange.Preset {
	return xchange.Preset{
		Name:   "Two Path",
		Source: "gigboard",
		Graph: xchange.Graph{
			Input:  "in",
			Output: "out",
			Nodes: []xchange.Node{
				{ID: "in", Kind: xchange.KindInput},
				{ID: "amp", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "82 Lead 800 100W", Role: xchange.RoleAmp, Enabled: true,
				}},
				{ID: "cab", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "4x12 Green 25W", Role: xchange.RoleCab, Enabled: true,
				}},
				{ID: "split", Kind: xchange.KindSplit},
				{ID: "a", Kind: xchange.KindBlock, Lane: "A", Block: &xchange.Block{
					Model: "Tape Echo", Role: xchange.RoleFX, Enabled: true,
				}},
				{ID: "b", Kind: xchange.KindBlock, Lane: "B", Block: &xchange.Block{
					Model: "Eleven Reverb", Role: xchange.RoleFX, Enabled: true,
				}},
				{ID: "mix", Kind: xchange.KindMix},
				{ID: "out", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{
				{From: "in", To: "amp"},
				{From: "amp", To: "cab"},
				{From: "cab", To: "split"},
				{From: "split", To: "a", Mix: &xchange.Mix{Level: math.Pow(10, -8.0/20), Pan: -1}},
				{From: "split", To: "b", Mix: &xchange.Mix{Level: 0.5, Pan: 1}},
				{From: "a", To: "mix"},
				{From: "b", To: "mix"},
				{From: "mix", To: "out"},
			},
		},
	}
}

// threeBranchTone is a split with three branches: valid in the IR, but the
// Gigboard's topologies have two paths at most.
func threeBranchTone() xchange.Preset {
	p := parallelTone()
	p.Graph.Nodes = append(p.Graph.Nodes, xchange.Node{
		ID: "c", Kind: xchange.KindBlock, Lane: "C", Block: &xchange.Block{
			Model: "BBD Delay", Role: xchange.RoleFX, Enabled: true,
		},
	})
	p.Graph.Edges = append(p.Graph.Edges,
		xchange.Edge{From: "split", To: "c", Mix: &xchange.Mix{Level: 0.5}},
		xchange.Edge{From: "c", To: "mix"},
	)
	return p
}

func containsText(values []string, want string) bool {
	for _, v := range values {
		if strings.Contains(v, want) {
			return true
		}
	}
	return false
}
