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

// The time lands and the level does not: nothing on a delay module measures a
// repeat level in decibels, so that one number is named instead of dropped in
// silence, and the module keeps its own.
func TestAMeasuredValueWithNoKnobIsNamed(t *testing.T) {
	preset := delayDraft()

	report, err := plan.Build(preset, "gigboard", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(preset, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	params := blockOf(t, encoded, "AIR Delay").Params
	if params["Delay"] != 320.0 || params["Sync"] != false {
		t.Fatalf("AIR Delay params = %+v, want the measured 320 ms with Sync off", params)
	}
	if got, ok := params["Feedback"].(float64); !ok || math.Abs(got-50.1) > 0.2 {
		t.Fatalf("Feedback = %v, want about 50 percent: minus 6 dB per repeat returns half the signal", params["Feedback"])
	}
	if lostContains(encoded.Lost, "AIR Delay: feedback") || lostContains(encoded.Lost, "AIR Delay: delay") {
		t.Fatalf("lost = %v, want both measured values placed", encoded.Lost)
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
						{Name: "Delay", Canonical: "time", Unit: xchange.UnitMillisecond, Value: 320,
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

// Everything a recording can say about a delay is calculable onto its knobs: the
// time in milliseconds, and the repeat level, which is the fraction a knob in
// per cent means. The one thing no delay takes is a measurement of something it
// has no knob for.
func TestTheModelsThatTakeTheValueAreTheOnesThatCarryIt(t *testing.T) {
	time := xchange.Param{Name: "Delay", Canonical: "time", Unit: xchange.UnitMillisecond, Value: 320,
		Raw: xchange.RawValue{Value: 320, Min: 320, Max: 320, Curve: xchange.CurveLinear}}
	level := xchange.Param{Name: "Feedback", Canonical: "feedback", Unit: xchange.UnitDecibel, Value: -6,
		Raw: xchange.RawValue{Value: -6, Min: -6, Max: -6, Curve: xchange.CurveLinear}}
	pitch := xchange.Param{Name: "Pitch", Canonical: "pitch", Unit: xchange.UnitHertz, Value: 440,
		Raw: xchange.RawValue{Value: 440, Min: 440, Max: 440, Curve: xchange.CurveLinear}}

	for _, model := range []string{"Tape Echo", "AIR Delay", "Dyn Delay", "Reverse Delay"} {
		if !Carries(model, time) {
			t.Fatalf("%s takes a time in milliseconds on its free-time face", model)
		}
		if !Carries(model, level) {
			t.Fatalf("%s takes a repeat level: its percentage is the same fraction in decibels", model)
		}
		if Carries(model, pitch) {
			t.Fatalf("%s has no pitch knob, so it cannot carry one", model)
		}
	}
}

// A measured time goes on the free-time face of the knob - the number, with Sync
// off - which is the shape the device's own blocks store. Without this a measured
// 320 ms had nowhere to land on a delay whose editor only offers divisions.
func TestAMeasuredTimeGoesOnTheFreeFaceOfASyncedKnob(t *testing.T) {
	preset := delayDraft()

	report, err := plan.Build(preset, "gigboard", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(preset, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if lostContains(encoded.Lost, "delay") {
		t.Fatalf("lost = %v, want the measured time placed", encoded.Lost)
	}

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
	if got := moduleValue(t, summary, "AIR Delay", "Delay"); got != float64(320) {
		t.Fatalf("Delay = %v, want the measured 320 ms", got)
	}
	if sync := moduleValue(t, summary, "AIR Delay", "Sync"); sync != false {
		t.Fatalf("Sync = %v, want off: the free time only reaches the device with Sync off", sync)
	}
}

// moduleValue is one written knob as the rig stores it: a number, a boolean or
// a label.
func moduleValue(t *testing.T, s rig.Summary, module, key string) any {
	t.Helper()
	for _, m := range s.Modules {
		if m.Name == module {
			return m.Params[key]
		}
	}
	t.Fatalf("module %q not in the rig", module)
	return nil
}

// A rate is the same two-faced knob as a time: the editor offers note divisions
// while Sync is on and a rate in hertz while it is off, so a measured 5 Hz has to
// switch Sync off to mean 5 Hz.
func TestAMeasuredRateGoesOnTheFreeFaceOfItsKnob(t *testing.T) {
	preset := delayDraft()
	preset.Graph.Nodes[2].Block = &xchange.Block{
		Model: "Tremolo", Role: xchange.RoleFX, Enabled: true,
		Params: []xchange.Param{
			{Name: "Rate", Canonical: "rate", Unit: xchange.UnitHertz, Value: 5,
				Raw: xchange.RawValue{Value: 5, Min: 5, Max: 5, Curve: xchange.CurveLinear}},
		},
	}

	report, err := plan.Build(preset, "gigboard", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(preset, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	params := blockOf(t, encoded, "Tremolo").Params
	if params["Rate"] != 5.0 || params["Sync"] != false {
		t.Fatalf("Tremolo params = %+v, want 5 Hz with Sync off", params)
	}
	if lostContains(encoded.Lost, "rate") {
		t.Fatalf("lost = %v, want the rate placed", encoded.Lost)
	}
}

// TestAKnobThatCannotReachSaysSo: a chorus rate of 0 Hz is not a knob the module
// lacks, it is a knob that starts at 0.1 Hz, and the report says which.
func TestAKnobThatCannotReachSaysSo(t *testing.T) {
	draft := xchange.Preset{
		Version: xchange.CurrentVersion,
		Name:    "Zero",
		Source:  xchange.SourceSketch,
		Graph: xchange.Graph{
			Input:  "in",
			Output: "out",
			Nodes: []xchange.Node{
				{ID: "in", Kind: xchange.KindInput},
				{ID: "amp", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "82 Lead 800 100W", Role: xchange.RoleAmp, Enabled: true,
				}},
				{ID: "chorus", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "Chorus", Role: xchange.RoleFX, Enabled: true,
					Params: []xchange.Param{{Name: "Rate", Canonical: "rate", Unit: xchange.UnitHertz, Value: 0,
						Raw: xchange.RawValue{Value: 0, Min: 0, Max: 0, Curve: xchange.CurveLinear}}},
				}},
				{ID: "out", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{
				{From: "in", To: "amp"},
				{From: "amp", To: "chorus"},
				{From: "chorus", To: "out"},
			},
		},
	}

	report, err := plan.Build(draft, "gigboard", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(draft, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	if !lostContains(encoded.Lost, "knob takes") && !lostContains(encoded.Lost, "knob is measured in") {
		t.Fatalf("lost = %v, want the knob's own reason", encoded.Lost)
	}
}
