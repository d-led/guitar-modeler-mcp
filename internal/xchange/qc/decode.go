// Package qc decodes a Quad Cortex preset into the neutral preset.
//
// The Cortex's eight rows are lanes: a one-row preset is a serial chain, and a
// multi-row preset becomes a split with one branch per row. Per-scene bypass is
// not represented — the IR has a single enabled state — so a block the preset
// bypasses on the current scene still decodes as a block.
package qc

import (
	"fmt"
	"sort"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	qdevice "github.com/d-led/guitar-modeler-mcp/internal/qc"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Device is the source identifier a decoded preset carries.
const Device = "quad-cortex"

// Decode turns a Quad Cortex preset into the neutral preset.
func Decode(preset *qdevice.BinaryPreset) (xchange.Preset, error) {
	d := qdevice.Default()
	neutral := xchange.Preset{
		Name:     preset.Name,
		Source:   Device,
		TempoBPM: float64(preset.Tempo),
		Graph:    graphOf(d.Catalog, preset),
	}
	if err := neutral.Validate(); err != nil {
		return xchange.Preset{}, fmt.Errorf("decode %q: %w", preset.Name, err)
	}
	return neutral, nil
}

func graphOf(cat *qdevice.Catalog, preset *qdevice.BinaryPreset) xchange.Graph {
	b := &builder{}
	in := b.add(xchange.KindInput)
	out := b.add(xchange.KindOutput)
	chains := sortedChains(preset.Chains)
	switch len(chains) {
	case 0:
		b.link(in, out)
	default:
		b.place(in, out, chains, cat)
	}
	return xchange.Graph{Input: in, Output: out, Nodes: b.nodes, Edges: b.edges}
}

func sortedChains(chains []*qdevice.Chain) []*qdevice.Chain {
	out := append([]*qdevice.Chain(nil), chains...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].GetRow() < out[j].GetRow() })
	return out
}

// place writes a single-row preset as one chain, and a multi-row preset as a
// split and a mix with a branch per row.
func (b *builder) place(in, out string, chains []*qdevice.Chain, cat *qdevice.Catalog) {
	if len(chains) == 1 {
		b.link(b.chain(in, blocksOf(cat, chains[0]), ""), out)
		return
	}
	split := b.add(xchange.KindSplit)
	merge := b.add(xchange.KindMix)
	b.link(in, split)
	for i, chain := range chains {
		b.link(b.chain(split, blocksOf(cat, chain), fmt.Sprintf("row %d", i)), merge)
	}
	b.link(merge, out)
}

func blocksOf(cat *qdevice.Catalog, chain *qdevice.Chain) []xchange.Block {
	models := append([]*qdevice.Model(nil), chain.Models...)
	sort.SliceStable(models, func(i, j int) bool { return models[i].GetColumn() < models[j].GetColumn() })

	out := make([]xchange.Block, 0, len(models))
	for _, model := range models {
		if block, ok := blockOf(cat, model); ok {
			out = append(out, block)
		}
	}
	return out
}

// blockOf resolves one wire model to a block; a model the catalog cannot name
// (an IO port, an unknown capture) is not a block and is skipped.
func blockOf(cat *qdevice.Catalog, model *qdevice.Model) (xchange.Block, bool) {
	spec, ok := cat.Model(int(model.GetHash()))
	if !ok || spec.Name == "" {
		return xchange.Block{}, false
	}
	return xchange.Block{
		Model:   spec.Name,
		BasedOn: spec.BasedOn,
		Role:    roleOf(spec.Category),
		Enabled: true,
		Params:  paramsOf(spec, model.Params),
	}, true
}

func roleOf(category string) xchange.Role {
	lower := strings.ToLower(category)
	switch {
	case strings.Contains(lower, "bass amplifier"):
		return xchange.RoleBassAmp
	case strings.Contains(lower, "amplifier"):
		return xchange.RoleAmp
	case strings.Contains(lower, "cabsim"):
		return xchange.RoleCab
	default:
		return xchange.RoleFX
	}
}

func paramsOf(spec *qdevice.ModelSpec, params []*qdevice.Param) []xchange.Param {
	out := make([]xchange.Param, 0, len(params))
	for _, p := range params {
		if len(p.ParamValues) == 0 || int(p.GetIndex()) >= len(spec.Params) {
			continue
		}
		knob, ok := paramOf(spec.Params[p.GetIndex()], p.ParamValues[0].GetFloatValue())
		if ok {
			out = append(out, knob)
		}
	}
	return out
}

// paramOf converts one wire value to its real value with the catalog's own
// scale. A placeholder or an unmeasured knob is skipped rather than guessed.
func paramOf(spec qdevice.ParamSpec, wire float32) (xchange.Param, bool) {
	if spec.Name == "" || strings.EqualFold(spec.Type, "empty") {
		return xchange.Param{}, false
	}
	knob := xchange.Param{
		Name: spec.Name, Canonical: cookbook.Canonical(spec.Name),
		Raw: xchange.RawValue{Value: float64(wire), Min: 0, Max: 1, Curve: xchange.CurveLinear},
	}
	real, err := spec.Denormalize(float64(wire))
	if err != nil {
		knob.Unit, knob.Value = xchange.UnitRaw, float64(wire)
		return knob, true
	}
	knob.Value = real
	knob.Unit = unitOf(spec)
	return knob, true
}

func unitOf(spec qdevice.ParamSpec) xchange.Unit {
	units := strings.ToLower(strings.TrimSpace(spec.Units))
	switch {
	case strings.Contains(units, "db"):
		return xchange.UnitDecibel
	case strings.Contains(units, "ms"):
		return xchange.UnitMillisecond
	case strings.Contains(units, "hz"):
		return xchange.UnitHertz
	case strings.Contains(units, "sec"):
		return xchange.UnitSecond
	case units == "%", strings.Contains(units, "percent"):
		return xchange.UnitPercent
	}
	if strings.EqualFold(spec.Type, "switch") || strings.EqualFold(spec.Type, "list") {
		return xchange.UnitIndex
	}
	return xchange.UnitRaw
}

// builder accumulates nodes and edges.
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

func (b *builder) chain(from string, blocks []xchange.Block, lane string) string {
	for _, block := range blocks {
		block := block
		id := b.add(xchange.KindBlock)
		b.nodes[len(b.nodes)-1].Block = &block
		b.nodes[len(b.nodes)-1].Lane = lane
		b.link(from, id)
		from = id
	}
	return from
}

func (b *builder) link(from, to string) {
	b.edges = append(b.edges, xchange.Edge{From: from, To: to})
}
