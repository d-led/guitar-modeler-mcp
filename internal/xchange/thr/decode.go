// Package thr decodes a Yamaha THR preset into the neutral preset.
//
// The THR's chain is fixed: a gate and a compressor ahead of the amp, then the
// modulation, echo and reverb blocks after it. The decode walks that physical
// order and includes only the blocks the preset has switched on.
package thr

import (
	"fmt"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	device "github.com/d-led/guitar-modeler-mcp/internal/thr"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Device is the source identifier a decoded preset carries.
const Device = "thr"

// Decode turns a THR preset into the neutral preset.
func Decode(spec device.Spec) (xchange.Preset, error) {
	preset := xchange.Preset{Name: spec.Name, Source: Device, Graph: graphOf(spec)}
	if err := preset.Validate(); err != nil {
		return xchange.Preset{}, fmt.Errorf("decode %q: %w", spec.Name, err)
	}
	return preset, nil
}

func graphOf(spec device.Spec) xchange.Graph {
	b := &builder{}
	in := b.add(xchange.KindInput)
	last := in
	if spec.NoiseGate {
		last = b.block(last, gateBlock(spec.GateParams))
	}
	if spec.Compressor {
		last = b.block(last, compBlock(spec.CompParams))
	}
	if spec.Amp != "" {
		last = b.block(last, ampBlock(spec))
	}
	if spec.Cab != "" {
		last = b.block(last, xchange.Block{Model: spec.Cab, Role: xchange.RoleCab, Enabled: true})
	}
	last = b.fx(last, spec.Mod, modParams(spec.ModParams))
	last = b.fx(last, spec.Echo, echoParams(spec.EchoParams))
	last = b.fx(last, spec.Reverb, reverbParams(spec.ReverbParams))
	out := b.add(xchange.KindOutput)
	b.link(last, out)
	return xchange.Graph{Input: in, Output: out, Nodes: b.nodes, Edges: b.edges}
}

func ampBlock(spec device.Spec) xchange.Block {
	role := xchange.RoleAmp
	if isBassCell(spec.Amp) {
		role = xchange.RoleBassAmp
	}
	return xchange.Block{
		Model: spec.Amp, Role: role, Enabled: true,
		Params: []xchange.Param{
			percent("Gain", spec.AmpParams.Gain),
			percent("Master", spec.AmpParams.Master),
			percent("Bass", spec.AmpParams.Bass),
			percent("Mid", spec.AmpParams.Mid),
			percent("Treble", spec.AmpParams.Treble),
		},
	}
}

func compBlock(p device.CompressorParams) xchange.Block {
	return xchange.Block{
		Model: "Compressor", Role: xchange.RoleFX, Enabled: true,
		Params: []xchange.Param{percent("Sustain", p.Sustain), percent("Level", p.Level)},
	}
}

func gateBlock(p device.GateParams) xchange.Block {
	return xchange.Block{
		Model: "Noise Gate", Role: xchange.RoleFX, Enabled: true,
		Params: []xchange.Param{percent("Threshold", p.Threshold), percent("Decay", p.Decay)},
	}
}

func modParams(p device.ModParams) []xchange.Param {
	return []xchange.Param{
		percent("Speed", p.Speed), percent("Depth", p.Depth), percent("PreDelay", p.PreDelay),
		percent("Feedback", p.Feedback), percent("Mix", p.Mix),
	}
}

func echoParams(p device.EchoParams) []xchange.Param {
	return []xchange.Param{
		millis("Time", p.Time), percent("Feedback", p.Feedback),
		percent("Bass", p.Bass), percent("Treble", p.Treble), percent("Mix", p.Mix),
	}
}

func reverbParams(p device.ReverbParams) []xchange.Param {
	return []xchange.Param{
		percent("Level", p.Level), percent("Decay", p.Decay),
		millis("PreDelay", p.PreDelay), percent("Tone", p.Tone), percent("Mix", p.Mix),
	}
}

// isBassCell reports whether the amp selector position belongs to the BASS
// group, whose models are real bass amps.
func isBassCell(name string) bool {
	for _, a := range device.Default().Amps {
		if a.Name == name {
			return a.Type == "BASS"
		}
	}
	return false
}

// percent builds a 0-100 knob, or nothing when the preset left it unset.
func percent(name string, value int) xchange.Param {
	return knob(name, value, xchange.UnitPercent)
}

// millis builds a millisecond knob, or nothing when the preset left it unset.
func millis(name string, value int) xchange.Param {
	return knob(name, value, xchange.UnitMillisecond)
}

func knob(name string, value int, unit xchange.Unit) xchange.Param {
	if value < 0 {
		value = device.Noon
	}
	return xchange.Param{
		Name: name, Canonical: cookbook.Canonical(name), Unit: unit, Value: float64(value),
		Raw: xchange.RawValue{Value: float64(value), Min: 0, Max: 100, Curve: xchange.CurveLinear},
	}
}

// builder accumulates nodes and edges along the single serial chain.
type builder struct {
	nodes []xchange.Node
	edges []xchange.Edge
	next  int
}

func (b *builder) add(kind xchange.Kind) string {
	b.next++
	id := fmt.Sprintf("n%d", b.next)
	b.nodes = append(b.nodes, xchange.Node{ID: id, Kind: kind})
	return id
}

func (b *builder) block(from string, block xchange.Block) string {
	id := b.add(xchange.KindBlock)
	b.nodes[len(b.nodes)-1].Block = &block
	b.link(from, id)
	return id
}

// fx places an effect only when the preset has one switched on.
func (b *builder) fx(from, model string, params []xchange.Param) string {
	if model == "" {
		return from
	}
	return b.block(from, xchange.Block{Model: model, Role: xchange.RoleFX, Enabled: true, Params: params})
}

func (b *builder) link(from, to string) {
	b.edges = append(b.edges, xchange.Edge{From: from, To: to})
}
