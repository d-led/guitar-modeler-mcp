package xchange

import (
	"math"
	"strings"
	"testing"
)

func TestSerialPresetValidates(t *testing.T) {
	// given a preset as a fixed-chain decoder would hand it over: an amp, a
	// cab and a delay, each knob carrying both a physical and a raw value
	preset := serialPreset()

	// then it is a valid neutral preset
	if err := preset.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestParallelPresetValidates(t *testing.T) {
	// given a preset with two branches merging back, as a Gigboard rig has
	preset := parallelPreset()

	// then the split, the branch mixes and the lane hints are all valid
	if err := preset.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

// TestDecibelParamsMayBeNegative guards the one physical unit that legitimately
// goes below zero: a level under unity is a value, not an error.
func TestDecibelParamsMayBeNegative(t *testing.T) {
	preset := serialPreset()
	tape := blockOf(t, &preset, "tape")
	tape.Params = append(tape.Params, Param{
		Name: "LEVEL", Canonical: "level", Unit: UnitDecibel, Value: -3.5,
		Raw: RawValue{Value: 3.5, Min: -12, Max: 12, Curve: CurveLinear},
	})

	if err := preset.Validate(); err != nil {
		t.Fatalf("a -3.5 dB level should validate: %v", err)
	}
}

func TestValidateRejectsMalformedPresets(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*testing.T, *Preset)
		want   string
	}{
		{"preset without a source", func(_ *testing.T, p *Preset) {
			p.Source = ""
		}, "source device"},
		{"negative tempo", func(_ *testing.T, p *Preset) {
			p.TempoBPM = -1
		}, "tempo"},
		{"unknown block role", func(t *testing.T, p *Preset) {
			blockOf(t, p, "amp").Role = "amplifier"
		}, `unknown role "amplifier"`},
		{"block without a model", func(t *testing.T, p *Preset) {
			blockOf(t, p, "cab").Model = ""
		}, "without a model"},
		{"unknown node kind", func(t *testing.T, p *Preset) {
			nodeOf(t, p, "out").Kind = "graph"
		}, `unknown kind "graph"`},
		{"structural node carrying a block", func(t *testing.T, p *Preset) {
			nodeOf(t, p, "in").Block = &Block{Model: "Tape Echo", Role: RoleFX}
		}, "carries a block"},
		{"block node without a block", func(t *testing.T, p *Preset) {
			nodeOf(t, p, "cab").Block = nil
		}, "has no block"},
		{"node without an id", func(t *testing.T, p *Preset) {
			nodeOf(t, p, "tape").ID = ""
		}, "without an id"},
		{"duplicate node id", func(t *testing.T, p *Preset) {
			p.Graph.Nodes = append(p.Graph.Nodes, p.Graph.Nodes[1])
		}, "duplicate node id"},
		{"unknown unit", func(t *testing.T, p *Preset) {
			paramOf(t, p, "tape", "MIX").Unit = "furlongs"
		}, `unknown unit "furlongs"`},
		{"negative time", func(t *testing.T, p *Preset) {
			paramOf(t, p, "tape", "TIME").Value = -1
		}, "outside 0..+Inf"},
		{"mix above 100 percent", func(t *testing.T, p *Preset) {
			paramOf(t, p, "tape", "MIX").Value = 130
		}, "outside 0..100"},
		{"gain above the faceplate scale", func(t *testing.T, p *Preset) {
			paramOf(t, p, "amp", "GAIN").Value = 11
		}, "outside 0..10"},
		{"fractional option index", func(t *testing.T, p *Preset) {
			mix := paramOf(t, p, "tape", "MIX")
			mix.Unit, mix.Value = UnitIndex, 1.5
		}, "not a whole number"},
		{"parameter without a canonical name", func(t *testing.T, p *Preset) {
			paramOf(t, p, "tape", "MIX").Canonical = ""
		}, "no canonical name"},
		{"inverted raw range", func(t *testing.T, p *Preset) {
			paramOf(t, p, "tape", "TIME").Raw.Min = 300
		}, "inverted"},
		{"unknown taper", func(t *testing.T, p *Preset) {
			paramOf(t, p, "tape", "TIME").Raw.Curve = "wobble"
		}, `unknown curve "wobble"`},
		{"log taper from zero", func(t *testing.T, p *Preset) {
			paramOf(t, p, "tape", "TIME").Raw.Curve = CurveLog
		}, "positive minimum"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			preset := serialPreset()
			tc.mutate(t, &preset)
			assertRejected(t, preset, tc.want)
		})
	}
}

func TestValidateRejectsRoutingProblems(t *testing.T) {
	tests := []struct {
		name   string
		base   func() Preset
		mutate func(*testing.T, *Preset)
		want   string
	}{
		{"edge to a missing node", serialPreset, func(t *testing.T, p *Preset) {
			p.Graph.Edges = append(p.Graph.Edges, Edge{From: "tape", To: "nowhere"})
		}, "unknown node"},
		{"node feeding itself", serialPreset, func(t *testing.T, p *Preset) {
			p.Graph.Edges = append(p.Graph.Edges, Edge{From: "tape", To: "tape"})
		}, "feeds itself"},
		{"duplicate edge", serialPreset, func(t *testing.T, p *Preset) {
			p.Graph.Edges = append(p.Graph.Edges, Edge{From: "in", To: "amp"})
		}, "duplicate edge"},
		{"cycle", serialPreset, func(t *testing.T, p *Preset) {
			p.Graph.Edges = append(p.Graph.Edges, Edge{From: "tape", To: "amp"})
		}, "cycle"},
		{"mix on a non-split edge", serialPreset, func(t *testing.T, p *Preset) {
			p.Graph.Edges[0].Mix = &Mix{Level: 1}
		}, "not a split"},
		{"mix level above unity", parallelPreset, func(t *testing.T, p *Preset) {
			branchEdge(t, p, "split", "a-amp").Mix.Level = 1.5
		}, "outside 0..1"},
		{"mix pan past the right", parallelPreset, func(t *testing.T, p *Preset) {
			branchEdge(t, p, "split", "b-amp").Mix.Pan = 1.2
		}, "outside -1..1"},
		{"negative mix delay", parallelPreset, func(t *testing.T, p *Preset) {
			branchEdge(t, p, "split", "a-amp").Mix.DelayMS = -5
		}, "is negative"},
		{"non-finite mix level", parallelPreset, func(t *testing.T, p *Preset) {
			branchEdge(t, p, "split", "a-amp").Mix.Level = math.NaN()
		}, "not a finite number"},
		{"split without two branches", parallelPreset, func(t *testing.T, p *Preset) {
			dropEdge(t, p, "split", "b-amp")
		}, "want at least 2"},
		{"mix without two inputs", parallelPreset, func(t *testing.T, p *Preset) {
			dropEdge(t, p, "a-amp", "mix")
		}, "want at least 2"},
		{"input naming a block", serialPreset, func(t *testing.T, p *Preset) {
			p.Graph.Input = "amp"
		}, "want an input"},
		{"missing input node", serialPreset, func(t *testing.T, p *Preset) {
			p.Graph.Input = "nope"
		}, "unknown node"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			preset := tc.base()
			tc.mutate(t, &preset)
			assertRejected(t, preset, tc.want)
		})
	}
}

func assertRejected(t *testing.T, preset Preset, want string) {
	t.Helper()
	err := preset.Validate()
	if err == nil {
		t.Fatalf("expected the preset to be rejected for %q", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error %q does not mention %q", err, want)
	}
}

// serialPreset is what a decoder for a fixed-chain device would produce:
// input → amp → cab → delay → output.
func serialPreset() Preset {
	return Preset{
		Version:  CurrentVersion,
		Name:     "Brown Sound",
		Source:   "ge200",
		TempoBPM: 120,
		Graph: Graph{
			Input:  "in",
			Output: "out",
			Nodes: []Node{
				{ID: "in", Kind: KindInput},
				{ID: "amp", Kind: KindBlock, Block: &Block{
					Model: "Brit 800", BasedOn: "Marshall JCM800", Role: RoleAmp, Enabled: true,
					Params: []Param{{
						Name: "GAIN", Canonical: "gain", Unit: UnitPerceptual, Value: 6.5,
						Raw: RawValue{Value: 65, Min: 0, Max: 100, Curve: CurveLinear},
					}},
				}},
				{ID: "cab", Kind: KindBlock, Block: &Block{
					Model: "4x12 Green", BasedOn: "Celestion Greenback 25W", Role: RoleCab, Enabled: true,
				}},
				{ID: "tape", Kind: KindBlock, Block: &Block{
					Model: "Tape Echo", Role: RoleFX, Enabled: true,
					Params: []Param{
						{Name: "TIME", Canonical: "time", Unit: UnitMillisecond, Value: 420,
							Raw: RawValue{Value: 42, Min: 0, Max: 100, Curve: CurveAudio}},
						{Name: "MIX", Canonical: "mix", Unit: UnitPercent, Value: 30,
							Raw: RawValue{Value: 30, Min: 0, Max: 100, Curve: CurveLinear}},
					},
				}},
				{ID: "out", Kind: KindOutput},
			},
			Edges: []Edge{
				{From: "in", To: "amp"},
				{From: "amp", To: "cab"},
				{From: "cab", To: "tape"},
				{From: "tape", To: "out"},
			},
		},
	}
}

// parallelPreset is what a decoder for a two-path device would produce: the
// input splits into lanes A and B, each with its own amp, and the branches
// merge with different levels and pans.
func parallelPreset() Preset {
	return Preset{
		Version: CurrentVersion,
		Name:    "Wet Dry",
		Source:  "gigboard",
		Graph: Graph{
			Input:  "in",
			Output: "out",
			Nodes: []Node{
				{ID: "in", Kind: KindInput},
				{ID: "split", Kind: KindSplit},
				{ID: "a-amp", Kind: KindBlock, Lane: "A", Block: &Block{
					Model: "82 Lead 800 100W", BasedOn: "Marshall JCM800", Role: RoleAmp, Enabled: true,
				}},
				{ID: "b-amp", Kind: KindBlock, Lane: "B", Block: &Block{
					Model: "65 Black SR", BasedOn: "Fender Twin Reverb", Role: RoleAmp, Enabled: true,
				}},
				{ID: "mix", Kind: KindMix},
				{ID: "out", Kind: KindOutput},
			},
			Edges: []Edge{
				{From: "in", To: "split"},
				{From: "split", To: "a-amp", Mix: &Mix{Level: 0.7, Pan: -0.5}},
				{From: "split", To: "b-amp", Mix: &Mix{Level: 0.3, Pan: 0.5}},
				{From: "a-amp", To: "mix"},
				{From: "b-amp", To: "mix"},
				{From: "mix", To: "out"},
			},
		},
	}
}

func nodeOf(t *testing.T, p *Preset, id string) *Node {
	t.Helper()
	for i := range p.Graph.Nodes {
		if p.Graph.Nodes[i].ID == id {
			return &p.Graph.Nodes[i]
		}
	}
	t.Fatalf("node %q is not in the fixture", id)
	return nil
}

func blockOf(t *testing.T, p *Preset, id string) *Block {
	t.Helper()
	node := nodeOf(t, p, id)
	if node.Block == nil {
		t.Fatalf("node %q has no block", id)
	}
	return node.Block
}

func paramOf(t *testing.T, p *Preset, block, name string) *Param {
	t.Helper()
	b := blockOf(t, p, block)
	for i := range b.Params {
		if b.Params[i].Name == name {
			return &b.Params[i]
		}
	}
	t.Fatalf("block %q has no parameter %q", block, name)
	return nil
}

func branchEdge(t *testing.T, p *Preset, from, to string) *Edge {
	t.Helper()
	for i := range p.Graph.Edges {
		if p.Graph.Edges[i].From == from && p.Graph.Edges[i].To == to {
			return &p.Graph.Edges[i]
		}
	}
	t.Fatalf("edge %s -> %s is not in the fixture", from, to)
	return nil
}

func dropEdge(t *testing.T, p *Preset, from, to string) {
	t.Helper()
	for i := range p.Graph.Edges {
		if p.Graph.Edges[i].From == from && p.Graph.Edges[i].To == to {
			p.Graph.Edges = append(p.Graph.Edges[:i], p.Graph.Edges[i+1:]...)
			return
		}
	}
	t.Fatalf("edge %s -> %s is not in the fixture", from, to)
}

// An intermediate representation written today must still be readable later, so
// the version is the first thing a reader checks.
func TestAPresetWithoutAVersionIsRejected(t *testing.T) {
	preset := serialPreset()
	preset.Version = 0

	if err := preset.Validate(); err == nil || !strings.Contains(err.Error(), "version") {
		t.Fatalf("Validate = %v, want a version error", err)
	}
}

func TestAPresetFromAFutureVersionIsRejected(t *testing.T) {
	preset := serialPreset()
	preset.Version = CurrentVersion + 1

	if err := preset.Validate(); err == nil || !strings.Contains(err.Error(), "version") {
		t.Fatalf("Validate = %v, want a version error", err)
	}
}

func TestAHintDoesNotChangeValidity(t *testing.T) {
	preset := serialPreset()
	preset.Graph.Nodes[1].Block.Hint = &Hint{
		Ingredient: "highgain",
		Reason:     "harmonic richness 18.6 dB",
		Measured:   map[string]float64{"gain": 68},
		Candidates: []Candidate{{Model: "99 PV51 II Lead", Score: 1}},
	}

	if err := preset.Validate(); err != nil {
		t.Fatalf("a preset with hints must validate: %v", err)
	}
}
