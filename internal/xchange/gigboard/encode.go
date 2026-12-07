package gigboard

import (
	"fmt"
	"math"
	"sort"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/modspec"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/plan"
)

// Encoded is a Gigboard rig spec built from a neutral preset and its plan, plus
// what the device could not take.
type Encoded struct {
	Spec     rig.Spec
	Lost     []string // blocks with no target model, no slot, or a collapsed path
	Verbatim []string // "block.knob" values copied because both sides use the unit
}

// Encode builds a Gigboard rig spec from a neutral preset and the plan made for
// it. Two parallel branches become SPS-1 or PS-1 when the device's fixed
// sections fit; otherwise the branches are flattened into one serial chain and
// the collapse is reported.
func Encode(p xchange.Preset, report plan.Report) (Encoded, error) {
	if report.Target != Device {
		return Encoded{}, fmt.Errorf("the plan targets %q, this encoder writes %q", report.Target, Device)
	}
	entries := entriesByBlock(report)
	e := Encoded{Spec: rig.Spec{Name: p.Name, Tempo: p.TempoBPM}}

	prefix, suffix, branches, mixes, parallel := sections(p)
	if parallel {
		switch {
		case len(branches) == 2 && parallelFits(prefix, branches, suffix):
			return e.parallel(prefix, branches, suffix, mixes, entries)
		case len(branches) == 2:
			e.Lost = append(e.Lost, "parallel routing collapsed: the Gigboard's fixed sections cannot hold these paths")
		default:
			e.Lost = append(e.Lost, fmt.Sprintf("parallel routing collapsed: the Gigboard has two paths, the source has %d", len(branches)))
		}
	}
	e.serial(p.Blocks(), entries)
	return e.finish()
}

// parallel places the two branches into the rig's own fixed sections.
func (e *Encoded) parallel(prefix []xchange.Block, branches [][]xchange.Block, suffix []xchange.Block, mixes []*xchange.Mix, entries map[string]plan.Entry) (Encoded, error) {
	e.Spec.Prefix = e.mapBlocks(prefix, entries)
	e.Spec.PathA = e.mapBlocks(branches[0], entries)
	e.Spec.PathB = e.mapBlocks(branches[1], entries)
	e.Spec.Suffix = e.mapBlocks(suffix, entries)
	if fitsSPS(len(prefix), len(branches[0]), len(branches[1]), len(suffix)) {
		e.Spec.Routing = rig.RoutingSPS
	} else {
		e.Spec.Routing = rig.RoutingPS
	}
	e.setMix(mixes)
	return e.finish()
}

// serial places every block into one chain, dropping what the 11 slots cannot
// hold.
func (e *Encoded) serial(blocks []xchange.Block, entries map[string]plan.Entry) {
	if len(blocks) > slotsTotal {
		for _, block := range blocks[slotsTotal:] {
			e.Lost = append(e.Lost, fmt.Sprintf("%s: the Gigboard has %d chain slots", block.Model, slotsTotal))
		}
		blocks = blocks[:slotsTotal]
	}
	e.Spec.Blocks = e.mapBlocks(blocks, entries)
}

// defaultCab is the neutral cabinet a rig gets when no cab block survived a
// conversion: the device's format expects one, and inventing a 1x12 is the
// least misleading way to honour that. The report says so.
const defaultCab = "1x12 Black Panel Lux"

func (e Encoded) finish() (Encoded, error) {
	amps, cabs := 0, 0
	for _, b := range specBlocks(e.Spec) {
		switch b.Type {
		case "Amp":
			amps++
		case "Cab":
			cabs++
		}
	}
	if amps == 0 {
		return Encoded{}, fmt.Errorf("no amp block could be placed on the Gigboard")
	}
	if cabs > 0 {
		return e, nil
	}
	if e.Spec.Routing != "" {
		return Encoded{}, fmt.Errorf("no cab block could be placed on the Gigboard")
	}
	e.Spec.Blocks = append(e.Spec.Blocks, rig.Block{Type: "Cab", Params: map[string]any{"CabType": defaultCab}})
	e.Lost = append(e.Lost, "no cab block was mapped: a neutral 1x12 cabinet was added")
	return e, nil
}

// setMix converts the branch mixes back to the rig's dB levels and -100..100
// pans.
func (e *Encoded) setMix(mixes []*xchange.Mix) {
	if len(mixes) < 2 {
		return
	}
	e.Spec.Para1Level, e.Spec.Para1Pan = mixer(mixes[0])
	e.Spec.Para2Level, e.Spec.Para2Pan = mixer(mixes[1])
	if mixes[0] != nil && mixes[0].DelayMS > 0 {
		delay := mixes[0].DelayMS
		e.Spec.ParaDelay = &delay
	}
}

func mixer(m *xchange.Mix) (level, pan *float64) {
	if m == nil {
		return nil, nil
	}
	gain := m.Level
	if gain <= 0 {
		gain = 1e-3 // silence on the device's dial
	}
	db := 20 * math.Log10(math.Min(1, gain))
	pan = func() *float64 { v := m.Pan * 100; return &v }()
	return &db, pan
}

func (e *Encoded) mapBlocks(blocks []xchange.Block, entries map[string]plan.Entry) []rig.Block {
	out := make([]rig.Block, 0, len(blocks))
	for _, block := range blocks {
		entry, known := entries[block.Model]
		if !known || !entry.Matched || entry.Target == "" {
			e.Lost = append(e.Lost, fmt.Sprintf("%s: %s", block.Model, planReason(entry, known)))
			continue
		}
		out = append(out, e.rigBlock(entry, block))
	}
	return out
}

func (e *Encoded) rigBlock(entry plan.Entry, block xchange.Block) rig.Block {
	out := rig.Block{Enabled: block.Enabled}
	switch xchange.Role(entry.Role) {
	case xchange.RoleAmp, xchange.RoleBassAmp:
		out.Type = "Amp"
		out.Params = map[string]any{"Type": entry.Target}
		e.carry(block, "Amp", entry.Carried, out.Params)
	case xchange.RoleCab:
		out.Type = "Cab"
		out.Params = map[string]any{"CabType": entry.Target}
	case xchange.RoleFX:
		out.Type = entry.Target
		out.Params = map[string]any{}
		e.carry(block, entry.Target, entry.Carried, out.Params)
		if len(out.Params) == 0 {
			out.Params = nil
		}
	}
	return out
}

// carry copies the knobs both devices measure the same way, or the option index
// of a list knob onto the same option, or a unitless value as its dial position
// on a percent knob.
func (e *Encoded) carry(source xchange.Block, specName string, carried []string, out map[string]any) {
	spec, ok := modspec.Get(specName)
	if !ok {
		return
	}
	keys := make([]string, 0, len(spec))
	for key := range spec {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, canonical := range carried {
		param, ok := paramByCanonical(source, canonical)
		if !ok {
			continue
		}
		key, value, ok := specValue(spec, keys, canonical, param)
		if !ok {
			// Nothing on this module takes the value: a measured delay time
			// cannot sit on a knob that lists note divisions, and a level in dB
			// cannot sit on a percentage. Saying so is the difference between a
			// preset that reads its default and one that plays the measurement.
			e.Lost = append(e.Lost, fmt.Sprintf("%s: %s = %g %s, and no knob on it takes that",
				source.Model, canonical, param.Value, param.Unit))
			continue
		}
		out[key] = value
		e.Verbatim = append(e.Verbatim, source.Model+"."+canonical)
	}
}

func specValue(spec modspec.Module, keys []string, canonical string, param xchange.Param) (string, any, bool) {
	for _, key := range keys {
		p := spec[key]
		if cookbook.Canonical(key) != canonical {
			continue
		}
		switch p.Kind {
		case "range", "sync":
			if value, ok := rangeValue(p, param); ok {
				return key, value, true
			}
		case "set":
			if index := int(param.Value); param.Unit == xchange.UnitIndex && index >= 0 && index < len(p.Values) {
				return key, p.Values[index], true
			}
		}
	}
	return "", nil, false
}

// rangeValue converts a knob value to the rig's own scale: the same unit as it
// stands, or a unitless source's dial position on a percent knob.
func rangeValue(p modspec.Param, param xchange.Param) (float64, bool) {
	if p.Min == nil || p.Max == nil {
		return 0, false
	}
	unit, scale := unitOf(p.Unit, *p.Min, *p.Max)
	if param.Unit == xchange.UnitRaw {
		position, ok := param.Position()
		if !ok || unit != xchange.UnitPercent {
			return 0, false
		}
		return *p.Min + position*(*p.Max-*p.Min), true
	}
	if unit != param.Unit || scale != 1 {
		return 0, false
	}
	if param.Value < *p.Min || param.Value > *p.Max {
		return 0, false
	}
	return param.Value, true
}

func paramByCanonical(block xchange.Block, canonical string) (xchange.Param, bool) {
	for _, p := range block.Params {
		if p.Canonical == canonical {
			return p, true
		}
	}
	return xchange.Param{}, false
}

func entriesByBlock(report plan.Report) map[string]plan.Entry {
	out := make(map[string]plan.Entry, len(report.Entries))
	for _, entry := range report.Entries {
		out[entry.Block] = entry
	}
	return out
}

func planReason(entry plan.Entry, known bool) string {
	if !known {
		return "not in the plan"
	}
	if entry.Reason != "" {
		return entry.Reason
	}
	return "no target model"
}

func specBlocks(spec rig.Spec) []rig.Block {
	out := append([]rig.Block{}, spec.Prefix...)
	out = append(out, spec.PathA...)
	out = append(out, spec.PathB...)
	out = append(out, spec.Suffix...)
	return append(out, spec.Blocks...)
}

func parallelFits(prefix []xchange.Block, branches [][]xchange.Block, suffix []xchange.Block) bool {
	if fitsSPS(len(prefix), len(branches[0]), len(branches[1]), len(suffix)) {
		return true
	}
	return len(prefix) == 0 && fitsPS(len(branches[0]), len(branches[1]), len(suffix))
}

func fitsSPS(prefix, a, b, suffix int) bool {
	return prefix <= spsPrefix && a <= spsPath && b <= spsPath && suffix <= spsSuffix
}

func fitsPS(a, b, suffix int) bool {
	return a <= psPathA && b <= psPathB && suffix <= slotsTotal-psPathA-psPathB
}

// sections splits a split/mix graph into the rig's own four sections. It
// reports false for a serial graph or one whose shape the rig cannot express.
func sections(p xchange.Preset) (prefix, suffix []xchange.Block, branches [][]xchange.Block, mixes []*xchange.Mix, ok bool) {
	g := newGraph(p)
	split, ok := g.firstOfKind(xchange.KindSplit)
	if !ok {
		return nil, nil, nil, nil, false
	}
	merge, ok := g.firstOfKind(xchange.KindMix)
	if !ok {
		return nil, nil, nil, nil, false
	}

	prefix, ok = g.blocksUntil(p.Graph.Input, split)
	if !ok {
		return nil, nil, nil, nil, false
	}
	for _, edge := range g.next[split] {
		branch, ok := g.blocksUntil(edge.To, merge)
		if !ok {
			return nil, nil, nil, nil, false
		}
		branches = append(branches, branch)
		mixes = append(mixes, edge.Mix)
	}
	suffix, ok = g.blocksUntilAfter(merge, p.Graph.Output)
	if !ok {
		return nil, nil, nil, nil, false
	}
	return prefix, suffix, branches, mixes, true
}

// graph is the preset's routing as adjacency and node lookups.
type graph struct {
	nodes map[string]xchange.Node
	next  map[string][]xchange.Edge
}

func newGraph(p xchange.Preset) graph {
	g := graph{nodes: make(map[string]xchange.Node, len(p.Graph.Nodes)), next: make(map[string][]xchange.Edge, len(p.Graph.Edges))}
	for _, n := range p.Graph.Nodes {
		g.nodes[n.ID] = n
	}
	for _, e := range p.Graph.Edges {
		g.next[e.From] = append(g.next[e.From], e)
	}
	return g
}

func (g graph) firstOfKind(kind xchange.Kind) (string, bool) {
	for _, n := range g.nodes {
		if n.Kind == kind {
			return n.ID, true
		}
	}
	return "", false
}

// blocksUntil collects the blocks on the path from id up to, but not
// including, stop.
func (g graph) blocksUntil(id, stop string) ([]xchange.Block, bool) {
	var out []xchange.Block
	for id != stop {
		n, ok := g.nodes[id]
		if !ok {
			return nil, false
		}
		if n.Kind == xchange.KindBlock && n.Block != nil {
			out = append(out, *n.Block)
		}
		edges := g.next[id]
		if len(edges) == 0 {
			return nil, false
		}
		id = edges[0].To
	}
	return out, true
}

// blocksUntilAfter collects the blocks from id's first successor through stop.
func (g graph) blocksUntilAfter(id, stop string) ([]xchange.Block, bool) {
	edges := g.next[id]
	if len(edges) == 0 {
		return nil, false
	}
	return g.blocksUntil(edges[0].To, stop)
}
