// Package gp200 decodes a Valeton GP-200 preset into the neutral preset.
//
// The device's eleven blocks are fixed-function, so the decode walks them in
// the preset's own routing order and keeps every block, including the ones
// switched off: they are part of the patch.
package gp200

import (
	"fmt"
	"math"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	device "github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Device is the source identifier a decoded preset carries.
const Device = "gp200"

// Decode turns a GP-200 preset into the neutral preset.
func Decode(p device.Preset) (xchange.Preset, error) {
	preset := xchange.Preset{
		Name:     p.PatchName,
		Source:   Device,
		TempoBPM: float64(p.Tempo),
		Graph:    graphOf(p),
	}
	if err := preset.Validate(); err != nil {
		return xchange.Preset{}, fmt.Errorf("decode %q: %w", p.PatchName, err)
	}
	return preset, nil
}

func graphOf(p device.Preset) xchange.Graph {
	b := &builder{}
	in := b.add(xchange.KindInput)
	out := b.add(xchange.KindOutput)
	last := in
	for _, slot := range p.Routing {
		block, ok := blockOf(p.Blocks[slot])
		if !ok {
			continue
		}
		id := b.addBlock(block)
		b.link(last, id)
		last = id
	}
	b.link(last, out)
	return xchange.Graph{Input: in, Output: out, Nodes: b.nodes, Edges: b.edges}
}

func blockOf(blk device.Block) (xchange.Block, bool) {
	name := device.EffectName(blk.EffectID)
	if name == "" {
		return xchange.Block{}, false
	}
	return xchange.Block{
		Model:   name,
		BasedOn: device.InspiredBy(name),
		Role:    roleOf(device.ModuleForBlock(int(blk.Slot))),
		Enabled: blk.Enabled,
		Params:  paramsOf(blk),
	}, true
}

func roleOf(module string) xchange.Role {
	switch module {
	case "AMP":
		return xchange.RoleAmp
	case "CAB":
		return xchange.RoleCab
	default:
		return xchange.RoleFX
	}
}

func paramsOf(blk device.Block) []xchange.Param {
	defs := device.Params(blk.EffectID)
	out := make([]xchange.Param, 0, len(defs))
	for _, def := range defs {
		if def.Name == "" || def.Index < 0 || def.Index >= len(blk.Params) {
			continue
		}
		out = append(out, paramOf(def, float64(blk.Params[def.Index])))
	}
	return out
}

func paramOf(def device.ParamDef, value float64) xchange.Param {
	param := xchange.Param{
		Name:      def.Name,
		Canonical: cookbook.Canonical(def.Name),
		Raw:       xchange.RawValue{Value: value, Min: def.Min, Max: def.Max, Curve: xchange.CurveLinear},
	}
	if def.Kind == "switch" || def.Kind == "combox" || len(def.Options) > 0 {
		param.Unit = xchange.UnitIndex
		param.Value = value
		param.Raw.Min = 0
		param.Raw.Max = math.Max(0, float64(len(def.Options)-1))
		return param
	}
	param.Unit, param.Value = unitOf(def)
	param.Value *= value
	return param
}

// unitOf gives a knob the unit its own scale implies: the editor's Hz/ms
// labels first, then the device's 0–100 knob convention. Anything else stays
// raw rather than claiming a scale nobody measured.
func unitOf(def device.ParamDef) (xchange.Unit, float64) {
	switch device.ParamUnit(def) {
	case "Hz":
		return xchange.UnitHertz, 1
	case "ms":
		return xchange.UnitMillisecond, 1
	}
	if def.Min >= 0 && def.Max <= 100 && def.Step > 0 {
		return xchange.UnitPercent, 1
	}
	return xchange.UnitRaw, 1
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

func (b *builder) addBlock(block xchange.Block) string {
	b.next++
	id := fmt.Sprintf("n%d", b.next)
	b.nodes = append(b.nodes, xchange.Node{ID: id, Kind: xchange.KindBlock, Block: &block})
	return id
}

func (b *builder) link(from, to string) {
	b.edges = append(b.edges, xchange.Edge{From: from, To: to})
}
