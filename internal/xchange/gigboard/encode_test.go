package gigboard

import (
	"math"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	device "github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/modspec"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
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
	report, err := plan.Build(neutral, "gigboard", ingredients.Lookup)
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
	report, err := plan.Build(neutral, "gigboard", ingredients.Lookup)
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
	report, err := plan.Build(neutral, "gigboard", ingredients.Lookup)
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

func TestEncodeTurnsAUnitlessKnobIntoItsDialPosition(t *testing.T) {
	// given a gain stored 25 on a 0..50 unitless scale
	neutral := ampCabTone()
	neutral.Graph.Nodes[1].Block.Params = []xchange.Param{{
		Name: "GainA", Canonical: "gain", Unit: xchange.UnitRaw, Value: 25,
		Raw: xchange.RawValue{Value: 25, Min: 0, Max: 50, Curve: xchange.CurveLinear},
	}}
	report, err := plan.Build(neutral, "gigboard", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}

	// when it is encoded
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then it lands halfway up the rig's 0..100 gain knob
	amp := specBlock(t, encoded.Spec, "Amp")
	if got := amp.Params["GainA"]; got != float64(50) {
		t.Fatalf("gain = %v, want 50 (half of 0..100)", got)
	}
}

func TestEncodeCarriesAnOptionIndexOntoTheSameOption(t *testing.T) {
	// given a Gigboard effect with a list knob set to its second option
	name, key, values := setKnobEffect(t)
	neutral := ampCabTone()
	neutral.Graph.Nodes = append(neutral.Graph.Nodes, xchange.Node{
		ID: "fx", Kind: xchange.KindBlock, Block: &xchange.Block{
			Model: name, Role: xchange.RoleFX, Enabled: true,
			Params: []xchange.Param{{
				Name: key, Canonical: cookbook.Canonical(key), Unit: xchange.UnitIndex, Value: 1,
				Raw: xchange.RawValue{Value: 1, Min: 0, Max: float64(len(values) - 1), Curve: xchange.CurveLinear},
			}},
		},
	})
	neutral.Graph.Edges = append(neutral.Graph.Edges,
		xchange.Edge{From: "cab", To: "fx"},
		xchange.Edge{From: "fx", To: "out"},
	)
	for i := range neutral.Graph.Edges {
		if neutral.Graph.Edges[i].To == "out" && neutral.Graph.Edges[i].From == "cab" {
			neutral.Graph.Edges[i].From = "fx"
		}
	}

	report, err := plan.Build(neutral, "gigboard", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the rig stores the option's own name, not its index
	fx := specBlock(t, encoded.Spec, name)
	if got := fx.Params[key]; got != values[1] {
		t.Fatalf("%s.%s = %v, want %q", name, key, got, values[1])
	}
}

// ampCabTone is a serial tone with a Gigboard amp and cab.
func ampCabTone() xchange.Preset {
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
				}},
				{ID: "cab", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "4x12 Green 25W", Role: xchange.RoleCab, Enabled: true,
				}},
				{ID: "out", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{
				{From: "in", To: "amp"}, {From: "amp", To: "cab"}, {From: "cab", To: "out"},
			},
		},
	}
}

// specBlock returns the first rig block of the given type.
func specBlock(t *testing.T, spec rig.Spec, blockType string) rig.Block {
	t.Helper()
	for _, b := range specBlocks(spec) {
		if b.Type == blockType {
			return b
		}
	}
	t.Fatalf("no %q block in the spec", blockType)
	return rig.Block{}
}

// setKnobEffect finds a catalog effect that has a list knob with options.
func setKnobEffect(t *testing.T) (name, key string, values []string) {
	t.Helper()
	catalogFX := map[string]bool{}
	for _, f := range catalog.New().FX() {
		catalogFX[f.Name] = true
	}
	for _, module := range modspec.Modules() {
		if !catalogFX[module] {
			continue
		}
		spec, _ := modspec.Get(module)
		for paramKey, p := range spec {
			if p.Kind == "set" && len(p.Values) > 1 {
				return module, paramKey, p.Values
			}
		}
	}
	t.Fatal("no catalog effect with a list knob")
	return "", "", nil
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

// A measured value the target module cannot express must be named: the AIR
// Delay's time knob lists note divisions, so a time in milliseconds has nowhere
// to go, and a silent drop would leave the module playing its own default.
func TestAValueTheDeviceKnobCannotTakeIsReported(t *testing.T) {
	// given a draft whose delay time and repeat level are measured numbers
	preset := delayDraft()

	// when it is planned and encoded for the Gigboard
	report, err := plan.Build(preset, "gigboard", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(preset, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the delay block is there with nothing set on it, and the report says
	// which values had no knob to land on
	if params := blockOf(t, encoded, "AIR Delay").Params; len(params) != 0 {
		t.Fatalf("AIR Delay params = %+v, want none: its time knob takes note divisions", params)
	}
	for _, want := range []string{"AIR Delay: delay = 320 ms", "AIR Delay: feedback = -6 dB"} {
		if !lostContains(encoded.Lost, want) {
			t.Fatalf("lost = %v, want %q", encoded.Lost, want)
		}
	}
}

// delayDraft is an amp and an AIR Delay whose time and level were measured.
func delayDraft() xchange.Preset {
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
					Model: "11 EPB II Hi-Lead", Role: xchange.RoleAmp, Enabled: true,
				}},
				{ID: "delay", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "AIR Delay", Role: xchange.RoleFX, Enabled: true,
					Params: []xchange.Param{
						{Name: "Delay", Canonical: "delay", Unit: xchange.UnitMillisecond, Value: 320,
							Raw: xchange.RawValue{Value: 320, Min: 320, Max: 320, Curve: xchange.CurveLinear}},
						{Name: "Feedback", Canonical: "feedback", Unit: xchange.UnitDecibel, Value: -6,
							Raw: xchange.RawValue{Value: -6, Min: -6, Max: -6, Curve: xchange.CurveLinear}},
					},
				}},
				{ID: "out", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{
				{From: "in", To: "amp"},
				{From: "amp", To: "delay"},
				{From: "delay", To: "out"},
			},
		},
	}
}

func blockOf(t *testing.T, encoded Encoded, model string) rig.Block {
	t.Helper()
	for _, block := range encoded.Spec.Blocks {
		if block.Type == model {
			return block
		}
	}
	t.Fatalf("no %q block in the encoded spec: %+v", model, encoded.Spec.Blocks)
	return rig.Block{}
}

func lostContains(lost []string, want string) bool {
	for _, line := range lost {
		if strings.Contains(line, want) {
			return true
		}
	}
	return false
}
