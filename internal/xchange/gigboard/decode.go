// Package gigboard decodes a HeadRush Gigboard rig into the neutral preset.
//
// The rig's routing topology decides the graph shape: a serial rig is a path,
// while SPS-1 and PS-1 become a split and a mix with the device's fixed section
// layout, so the two paths survive as branches instead of disappearing into one
// long chain.
package gigboard

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/modspec"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Device is the source identifier a decoded preset carries.
const Device = "gigboard"

// The Gigboard's fixed slot layout (see rig.chain.slots): SPS-1 is 3 shared,
// 3 + 3 parallel, 2 shared; PS-1 is 3 + 5 parallel then the shared rest.
const (
	slotsTotal = 11
	spsPrefix  = 3
	spsPath    = 3
	spsSuffix  = 2
	psPathA    = 3
	psPathB    = 5

	emptySlot = "Empty Slot"
)

// Decode turns a described rig into the neutral preset.
func Decode(s rig.Summary) (xchange.Preset, error) {
	preset := xchange.Preset{Version: xchange.CurrentVersion, Name: s.Name, Source: Device, TempoBPM: s.Tempo, Graph: graphFor(s)}
	if err := preset.Validate(); err != nil {
		return xchange.Preset{}, fmt.Errorf("decode %q: %w", s.Name, err)
	}
	return preset, nil
}

func graphFor(s rig.Summary) xchange.Graph {
	slots := padded(s.Slots)
	modules := moduleIndex(s.Modules)
	switch rig.Routing(s.Routing) {
	case rig.RoutingSPS:
		if g, ok := parallelGraph(slots, modules, s.Mixer, spsPrefix, spsPath, spsPath); ok {
			return g
		}
	case rig.RoutingPS:
		if g, ok := parallelGraph(slots, modules, s.Mixer, 0, psPathA, psPathB); ok {
			return g
		}
	}
	return serialGraph(slots, modules)
}

func padded(slots []string) []string {
	out := make([]string, slotsTotal)
	copy(out, slots)
	return out
}

func moduleIndex(modules []rig.SummaryModule) map[string]rig.SummaryModule {
	index := make(map[string]rig.SummaryModule, len(modules))
	for _, m := range modules {
		index[m.Name] = m
	}
	return index
}

func serialGraph(slots []string, modules map[string]rig.SummaryModule) xchange.Graph {
	b := &builder{}
	in := b.add(xchange.KindInput, nil, "")
	out := b.add(xchange.KindOutput, nil, "")
	b.link(b.chain(in, blocksIn(slots, modules), ""), out, nil)
	return b.graph(in, out)
}

// parallelGraph builds the split/mix graph for a two-path rig, and reports
// false when either path holds no block: a one-branch "split" is not a routing
// the IR allows, so the caller falls back to a serial path.
func parallelGraph(slots []string, modules map[string]rig.SummaryModule, mixer rig.MixerSummary, prefixLen, aLen, bLen int) (xchange.Graph, bool) {
	prefix := blocksIn(slots[:prefixLen], modules)
	a := blocksIn(slots[prefixLen:prefixLen+aLen], modules)
	b := blocksIn(slots[prefixLen+aLen:prefixLen+aLen+bLen], modules)
	suffix := blocksIn(slots[prefixLen+aLen+bLen:], modules)
	if len(a) == 0 || len(b) == 0 {
		return xchange.Graph{}, false
	}

	g := &builder{}
	in := g.add(xchange.KindInput, nil, "")
	out := g.add(xchange.KindOutput, nil, "")
	split := g.add(xchange.KindSplit, nil, "")
	g.link(g.chain(in, prefix, ""), split, nil)

	endA := g.branch(split, a, "A", mixOf(mixer.Para1Level, mixer.Para1Pan, mixer.ParaDelay))
	endB := g.branch(split, b, "B", mixOf(mixer.Para2Level, mixer.Para2Pan, mixer.ParaDelay))
	merge := g.add(xchange.KindMix, nil, "")
	g.link(endA, merge, nil)
	g.link(endB, merge, nil)

	g.link(g.chain(merge, suffix, ""), out, nil)
	return g.graph(in, out), true
}

// mixOf converts the rig's per-path mixer values (dB level, -100..100 pan,
// milliseconds delay) into the IR's branch mix. A boost above unity is clamped:
// the IR expresses branch attenuation and pan, not gain.
func mixOf(levelDB, pan, delayMS float64) *xchange.Mix {
	return &xchange.Mix{
		Level:   math.Min(1, math.Pow(10, levelDB/20)),
		Pan:     pan / 100,
		DelayMS: delayMS,
	}
}

func blocksIn(slots []string, modules map[string]rig.SummaryModule) []xchange.Block {
	out := make([]xchange.Block, 0, len(slots))
	for _, slot := range slots {
		if block, ok := blockFor(slot, modules); ok {
			out = append(out, block)
		}
	}
	return out
}

func blockFor(slot string, modules map[string]rig.SummaryModule) (xchange.Block, bool) {
	if slot == "" || slot == emptySlot {
		return xchange.Block{}, false
	}
	module, known := modules[slot]
	role := roleOf(slot, module.Params)
	model := modelOf(slot, module.Params, role)
	return xchange.Block{
		Model:   model,
		BasedOn: hardwareOf(model, role),
		Role:    role,
		Enabled: known && module.On,
		Params:  paramsOf(slot, module.Params),
	}, true
}

// hardware is the catalog the decoder reads the "stands for" text from, built
// once: one rig can hold eleven blocks and the index is the same for each.
var hardware = sync.OnceValue(catalog.New)

// hardwareOf is the real hardware a model stands for, which the neutral preset
// carries so that a rig can be offered the same speaker or pedal on another
// device. A model the catalog does not describe stands for nothing it can name,
// and the block says so by carrying no text rather than a guess.
func hardwareOf(model string, role xchange.Role) string {
	c := hardware()
	switch role {
	case xchange.RoleAmp, xchange.RoleBassAmp:
		if amp, ok := c.Amp(model); ok {
			return amp.ModeledAfter
		}
	case xchange.RoleCab:
		if cab, ok := c.Cab(model); ok {
			return cab.ModeledAfter
		}
	default:
		if fx, ok := c.FXByName(model); ok {
			return fx.ModeledAfter
		}
	}
	return ""
}

// roleOf classifies a module instance by its type, ignoring the " 2" a repeated
// instance carries. Both kinds of amplifier load the same Amp module, so the
// catalog decides whether the model it selects is a bass amp.
func roleOf(slot string, params map[string]any) xchange.Role {
	switch rig.SlotModel(slot) {
	case "Amp":
		if catalog.IsBassAmp(str(params["Type"])) {
			return xchange.RoleBassAmp
		}
		return xchange.RoleAmp
	case "Cab":
		return xchange.RoleCab
	default:
		return xchange.RoleFX
	}
}

// modelOf is the model the block loads: the amp or cab the module's own
// parameter selects, or the effect type for an FX module.
func modelOf(slot string, params map[string]any, role xchange.Role) string {
	switch {
	case (role == xchange.RoleAmp || role == xchange.RoleBassAmp) && str(params["Type"]) != "":
		return str(params["Type"])
	case role == xchange.RoleCab && str(params["CabType"]) != "":
		return str(params["CabType"])
	default:
		return rig.SlotModel(slot)
	}
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func paramsOf(slot string, raw map[string]any) []xchange.Param {
	spec, ok := modspec.Get(rig.SlotModel(slot))
	if !ok || len(raw) == 0 {
		return nil
	}
	names := make([]string, 0, len(raw))
	for name := range raw {
		names = append(names, name)
	}
	sort.Strings(names)

	out := make([]xchange.Param, 0, len(names))
	for _, name := range names {
		if param, ok := paramOf(name, raw[name], spec[name]); ok {
			out = append(out, param)
		}
	}
	return out
}

// paramOf converts one stored value. A model selector (the amp's Type, the
// cab's CabType) already names the block, so it is not a knob and is skipped.
func paramOf(name string, value any, spec modspec.Param) (xchange.Param, bool) {
	switch v := value.(type) {
	case bool:
		return indexParam(name, 0, 1, boolIndex(v)), true
	case string:
		if spec.Kind != "set" {
			return xchange.Param{}, false
		}
		index, ok := optionIndex(spec.Values, v)
		if !ok {
			return xchange.Param{}, false
		}
		return indexParam(name, 0, float64(len(spec.Values)-1), index), true
	case float64:
		return numericParam(name, v, spec)
	}
	return xchange.Param{}, false
}

func numericParam(name string, value float64, spec modspec.Param) (xchange.Param, bool) {
	if spec.Kind == "set" && len(spec.Values) > 0 {
		return indexParam(name, 0, float64(len(spec.Values)-1), value), true
	}
	// A "sync" knob is a range knob whose module also offers note-value sync;
	// with sync off it holds the unit the spec declares (ms, Hz, …), so it
	// carries the same scale as a plain range.
	if spec.Kind != "range" && spec.Kind != "sync" {
		return xchange.Param{}, false
	}
	if spec.Min == nil || spec.Max == nil {
		return freeFaceParam(name, value, spec)
	}
	unit, scale := unitOf(spec.Unit, *spec.Min, *spec.Max)
	return xchange.Param{
		Name:      name,
		Canonical: cookbook.Canonical(name),
		Unit:      unit,
		Value:     value * scale,
		Raw: xchange.RawValue{
			Value: value, Min: *spec.Min, Max: *spec.Max, Curve: xchange.CurveLinear,
		},
	}, true
}

// freeFaceParam reads a synced knob that holds a plain number. The extracted
// spec publishes no bounds for that face - the editor only ever showed the note
// divisions - so the device's own number is read as it stands, in the unit the
// module declares. With no range there is no position, and a conversion asks the
// target's own knob rather than guessing.
func freeFaceParam(name string, value float64, spec modspec.Param) (xchange.Param, bool) {
	if spec.Kind != "sync" {
		return xchange.Param{}, false
	}
	unit, scale := unitOf(spec.Unit, 0, 0)
	if unit == xchange.UnitRaw {
		return xchange.Param{}, false
	}
	return xchange.Param{
		Name:      name,
		Canonical: cookbook.Canonical(name),
		Unit:      unit,
		Value:     value * scale,
		Raw:       xchange.RawValue{Value: value, Curve: xchange.CurveLinear},
	}, true
}

func indexParam(name string, low, high, value float64) xchange.Param {
	return xchange.Param{
		Name:      name,
		Canonical: cookbook.Canonical(name),
		Unit:      xchange.UnitIndex,
		Value:     value,
		Raw:       xchange.RawValue{Value: value, Min: low, Max: high, Curve: xchange.CurveLinear},
	}
}

func boolIndex(v bool) float64 {
	if v {
		return 1
	}
	return 0
}

func optionIndex(values []string, want string) (float64, bool) {
	for i, v := range values {
		if strings.EqualFold(v, want) {
			return float64(i), true
		}
	}
	return 0, false
}

// unitOf maps the module spec's unit text to a canonical unit and the factor
// that carries the stored value into it. A percent range wider than 0..100
// stays raw rather than claiming a scale the IR would then reject.
func unitOf(specUnit string, low, high float64) (xchange.Unit, float64) {
	switch strings.TrimSpace(specUnit) {
	case "%":
		if low >= 0 && high <= 100 {
			return xchange.UnitPercent, 1
		}
		return xchange.UnitRaw, 1
	case "dB":
		return xchange.UnitDecibel, 1
	case "Hz":
		return xchange.UnitHertz, 1
	case "kHz":
		return xchange.UnitHertz, 1000
	case "ms":
		return xchange.UnitMillisecond, 1
	case "s", "sec":
		return xchange.UnitSecond, 1
	case "µs":
		return xchange.UnitMillisecond, 0.001
	}
	return xchange.UnitRaw, 1
}

// builder accumulates nodes and edges so the graph shapes stay readable.
type builder struct {
	nodes []xchange.Node
	edges []xchange.Edge
	next  int
}

func (b *builder) add(kind xchange.Kind, block *xchange.Block, lane string) string {
	b.next++
	id := fmt.Sprintf("n%d", b.next)
	b.nodes = append(b.nodes, xchange.Node{ID: id, Kind: kind, Block: block, Lane: lane})
	return id
}

// chain appends a serial run of blocks after from and returns the last node.
func (b *builder) chain(from string, blocks []xchange.Block, lane string) string {
	for _, block := range blocks {
		block := block
		id := b.add(xchange.KindBlock, &block, lane)
		b.link(from, id, nil)
		from = id
	}
	return from
}

// branch is chain with the branch's mix carried on its first edge.
func (b *builder) branch(from string, blocks []xchange.Block, lane string, mix *xchange.Mix) string {
	for i, block := range blocks {
		block := block
		id := b.add(xchange.KindBlock, &block, lane)
		var edgeMix *xchange.Mix
		if i == 0 {
			edgeMix = mix
		}
		b.link(from, id, edgeMix)
		from = id
	}
	return from
}

func (b *builder) link(from, to string, mix *xchange.Mix) {
	b.edges = append(b.edges, xchange.Edge{From: from, To: to, Mix: mix})
}

func (b *builder) graph(input, output string) xchange.Graph {
	return xchange.Graph{Input: input, Output: output, Nodes: b.nodes, Edges: b.edges}
}
