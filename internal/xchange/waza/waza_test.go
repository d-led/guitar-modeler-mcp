package waza

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	device "github.com/d-led/guitar-modeler-mcp/internal/waza"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/plan"
)

func TestDecodeWalksTheFixedChainInPlaybackOrder(t *testing.T) {
	// given a Waza Air patch with every block set
	d := device.Default()
	on := true
	off := false
	tmpl, err := device.TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}
	patch := device.ApplySpec(tmpl, device.Spec{
		Name: "Waza Tone", Amp: d.Amps[0].Name, Gain: 70, Volume: 60,
		Booster: d.Boosters[0].Name, BoosterOn: &on,
		Mod: d.ModFX[0].Name, ModOn: &on,
		Delay: d.Delays[0].Name, DelayOn: &on, DelayTime: 420,
		Reverb: d.Reverbs[0].Name, ReverbOn: &on,
		NSOn: &off,
	})

	// when it is decoded
	preset, err := Decode(patch.Name, patch.ReadParams())
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// then the blocks play booster → amp → mod → delay → reverb
	want := []string{d.Boosters[0].Name, d.Amps[0].Name, d.ModFX[0].Name, d.Delays[0].Name, d.Reverbs[0].Name}
	if got := models(preset); !equal(got, want) {
		t.Fatalf("models = %v, want %v", got, want)
	}

	// and the amp gain and delay time keep their units
	amp := blockNamed(t, preset, d.Amps[0].Name)
	if got := paramNamed(t, amp, "gain"); got.Unit != xchange.UnitPercent || got.Value != 70 {
		t.Fatalf("amp gain = %g %s, want 70 percent", got.Value, got.Unit)
	}
	delay := blockNamed(t, preset, d.Delays[0].Name)
	if got := paramNamed(t, delay, "time"); got.Unit != xchange.UnitMillisecond || got.Value != 420 {
		t.Fatalf("delay time = %g %s, want 420 ms", got.Value, got.Unit)
	}
}

func TestEncodeKeepsTheWazaBlocksAndKnobs(t *testing.T) {
	// given a decoded Waza tone
	d := device.Default()
	on := true
	tmpl, err := device.TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}
	patch := device.ApplySpec(tmpl, device.Spec{
		Name: "Round", Amp: d.Amps[0].Name, Gain: 70,
		Delay: d.Delays[0].Name, DelayOn: &on, DelayTime: 420,
	})
	neutral, err := Decode(patch.Name, patch.ReadParams())
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// when it is planned and encoded back
	report, err := plan.Build(neutral, "wazaair", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the blocks and the same-unit knobs come back
	if encoded.Spec.Amp != d.Amps[0].Name || encoded.Spec.Gain != 70 {
		t.Fatalf("amp = %q gain %d, want %q and 70", encoded.Spec.Amp, encoded.Spec.Gain, d.Amps[0].Name)
	}
	if encoded.Spec.Delay != d.Delays[0].Name || encoded.Spec.DelayTime != 420 {
		t.Fatalf("delay = %q time %d, want %q and 420", encoded.Spec.Delay, encoded.Spec.DelayTime, d.Delays[0].Name)
	}
}

func TestEncodeTurnsAUnitlessKnobIntoItsDialPosition(t *testing.T) {
	// given a Waza tone whose gain sits 10 on a 0..40 unitless scale
	amp := device.Default().Amps[0].Name
	neutral := xchange.Preset{
		Source: "wazaair",
		Graph: xchange.Graph{
			Input:  "in",
			Output: "out",
			Nodes: []xchange.Node{
				{ID: "in", Kind: xchange.KindInput},
				{ID: "amp", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: amp, Role: xchange.RoleAmp, Enabled: true,
					Params: []xchange.Param{{
						Name: "Gain", Canonical: "gain", Unit: xchange.UnitRaw, Value: 10,
						Raw: xchange.RawValue{Value: 10, Min: 0, Max: 40, Curve: xchange.CurveLinear},
					}},
				}},
				{ID: "out", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{{From: "in", To: "amp"}, {From: "amp", To: "out"}},
		},
	}
	report, err := plan.Build(neutral, "wazaair", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}

	// when it is encoded
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then it lands a quarter of the way up the Waza's percent gain knob
	if encoded.Spec.Gain != 25 {
		t.Fatalf("gain = %d, want 25", encoded.Spec.Gain)
	}
}

// The hint that a knob exists in another unit has to be looked up on the target
// block: asked with the source's model name, the Air's tables found nothing and
// the report claimed the device had no such knob at all.
func TestEncodeNamesTheKnobThatMeasuresTheValueInAnotherUnit(t *testing.T) {
	// given a delay whose feedback arrives as a rate in hertz
	amp := device.Default().Amps[0].Name
	delay := device.Default().Delays[0].Name
	neutral := xchange.Preset{
		Source: "wazaair",
		Graph: xchange.Graph{
			Input:  "in",
			Output: "out",
			Nodes: []xchange.Node{
				{ID: "in", Kind: xchange.KindInput},
				{ID: "amp", Kind: xchange.KindBlock, Block: &xchange.Block{Model: amp, Role: xchange.RoleAmp, Enabled: true}},
				{ID: "delay", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: delay, Role: xchange.RoleFX, Enabled: true,
					Params: []xchange.Param{{
						Name: "Feedback", Canonical: "feedback", Unit: xchange.UnitHertz, Value: 3,
					}},
				}},
				{ID: "out", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{
				{From: "in", To: "amp"}, {From: "amp", To: "delay"}, {From: "delay", To: "out"},
			},
		},
	}
	report := plan.Report{Target: "wazaair", Entries: []plan.Entry{
		{Block: amp, Role: "amp", Target: amp, Matched: true},
		{Block: delay, Role: "fx", Target: delay, Matched: true, Carried: []string{"feedback"}},
	}}

	// when it is encoded
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the report names the delay's own knob and the unit it reads
	if !containsText(encoded.Lost, "its Feedback knob is a percentage") {
		t.Fatalf("lost = %v, want the Feedback knob's unit named", encoded.Lost)
	}
}

func TestEncodeReportsACabinetTheAirCannotTake(t *testing.T) {
	// given a neutral tone with a cab block and a plan that matched it
	amp := device.Default().Amps[0].Name
	neutral := xchange.Preset{
		Source: "gigboard",
		Graph: xchange.Graph{
			Input:  "in",
			Output: "out",
			Nodes: []xchange.Node{
				{ID: "in", Kind: xchange.KindInput},
				{ID: "amp", Kind: xchange.KindBlock, Block: &xchange.Block{Model: amp, Role: xchange.RoleAmp, Enabled: true}},
				{ID: "cab", Kind: xchange.KindBlock, Block: &xchange.Block{Model: "4x12 Green 25W", Role: xchange.RoleCab, Enabled: true}},
				{ID: "out", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{
				{From: "in", To: "amp"}, {From: "amp", To: "cab"}, {From: "cab", To: "out"},
			},
		},
	}
	report := plan.Report{Target: "wazaair", Entries: []plan.Entry{
		{Block: amp, Role: "amp", Target: amp, Matched: true},
		{Block: "4x12 Green 25W", Role: "cab", Target: "Cab", Matched: true},
	}}

	// when it is encoded
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the cab is reported, not silently dropped
	if !containsText(encoded.Lost, "no cabinet model") {
		t.Fatalf("lost = %v, want the missing cabinet named", encoded.Lost)
	}
}

func models(p xchange.Preset) []string {
	var out []string
	for _, n := range p.Graph.Nodes {
		if n.Kind == xchange.KindBlock && n.Block != nil {
			out = append(out, n.Block.Model)
		}
	}
	return out
}

func blockNamed(t *testing.T, p xchange.Preset, model string) xchange.Block {
	t.Helper()
	for _, n := range p.Graph.Nodes {
		if n.Block != nil && n.Block.Model == model {
			return *n.Block
		}
	}
	t.Fatalf("block %q is not in the preset", model)
	return xchange.Block{}
}

func paramNamed(t *testing.T, b xchange.Block, canonical string) xchange.Param {
	t.Helper()
	for _, p := range b.Params {
		if p.Canonical == canonical {
			return p
		}
	}
	t.Fatalf("block %q has no %q knob", b.Model, canonical)
	return xchange.Param{}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func containsText(values []string, want string) bool {
	for _, v := range values {
		if strings.Contains(v, want) {
			return true
		}
	}
	return false
}
