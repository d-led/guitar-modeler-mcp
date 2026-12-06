// Package waza decodes a BOSS Waza Air patch into the neutral preset.
//
// The Air's chain is fixed: noise gate, booster, amp, then the MOD, FX, delay
// and reverb blocks. The decode walks that order and includes only the blocks
// the patch has switched on.
package waza

import (
	"fmt"
	"sort"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	device "github.com/d-led/guitar-modeler-mcp/internal/waza"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Device is the source identifier a decoded preset carries.
const Device = "wazaair"

// Decode turns a Waza Air patch into the neutral preset.
func Decode(name string, pr device.Params) (xchange.Preset, error) {
	preset := xchange.Preset{Name: name, Source: Device, Graph: graphOf(pr)}
	if err := preset.Validate(); err != nil {
		return xchange.Preset{}, fmt.Errorf("decode %q: %w", name, err)
	}
	return preset, nil
}

func graphOf(pr device.Params) xchange.Graph {
	b := &builder{}
	in := b.add(xchange.KindInput)
	last := in
	if pr.NSOn != nil && *pr.NSOn {
		last = b.block(last, xchange.Block{
			Model: "Noise Gate", Role: xchange.RoleFX, Enabled: true,
			Params: []xchange.Param{percent("Threshold", pr.NSThreshold), percent("Release", pr.NSRelease)},
		})
	}
	if active(pr.BoosterOn, pr.BoosterType) {
		last = b.block(last, xchange.Block{
			Model: pr.BoosterType, BasedOn: basedOn("booster", pr.BoosterType),
			Role: xchange.RoleFX, Enabled: true,
			Params: []xchange.Param{
				percent("Drive", pr.BoosterDrive), raw("Bottom", pr.BoosterBottom, -50, 50),
				percent("Tone", pr.BoosterTone), percent("Solo Level", pr.BoosterSoloLevel),
				percent("Level", pr.BoosterLevel), percent("Direct Mix", pr.BoosterDirectMix),
			},
		})
	}
	if pr.AmpType != "" {
		last = b.block(last, xchange.Block{
			Model: pr.AmpType, BasedOn: basedOn("amp", pr.AmpType),
			Role: xchange.RoleAmp, Enabled: true,
			Params: []xchange.Param{
				percent("Gain", pr.AmpGain), percent("Volume", pr.AmpVolume),
				percent("Bass", pr.AmpBass), percent("Middle", pr.AmpMiddle),
				percent("Treble", pr.AmpTreble), percent("Presence", pr.AmpPresence),
			},
		})
	}
	last = b.effect(last, pr.ModType, active(pr.ModOn, pr.ModType), pr.ModParams)
	last = b.effect(last, pr.FXType, active(pr.FXOn, pr.FXType), pr.FXParams)
	if active(pr.DelayOn, pr.DelayType) {
		last = b.block(last, xchange.Block{
			Model: pr.DelayType, BasedOn: basedOn("delay", pr.DelayType),
			Role: xchange.RoleFX, Enabled: true,
			Params: []xchange.Param{
				millis("Time", pr.DelayTime), percent("Feedback", pr.DelayFeedback),
				raw("High Cut", pr.DelayHighCut, 0, 14), percent("Level", pr.DelayLevel),
				percent("Direct Mix", pr.DelayDirectMix),
			},
		})
	}
	if active(pr.ReverbOn, pr.ReverbType) {
		last = b.block(last, xchange.Block{
			Model: pr.ReverbType, BasedOn: basedOn("reverb", pr.ReverbType),
			Role: xchange.RoleFX, Enabled: true,
			Params: []xchange.Param{
				seconds("Time", pr.ReverbTime), millis("Pre Delay", pr.ReverbPreDelay),
				percent("Level", pr.ReverbLevel), percent("Direct Mix", pr.ReverbDirectMix),
			},
		})
	}
	out := b.add(xchange.KindOutput)
	b.link(last, out)
	return xchange.Graph{Input: in, Output: out, Nodes: b.nodes, Edges: b.edges}
}

// active reports whether a block plays: a type must be set and, when the patch
// states an on/off value, it must be on.
func active(on *bool, kind string) bool {
	if kind == "" {
		return false
	}
	return on == nil || *on
}

// basedOn resolves the real hardware a model emulates, "" when undocumented.
func basedOn(family, name string) string {
	d := device.Default()
	var list []device.Item
	switch family {
	case "amp":
		list = d.Amps
	case "booster":
		list = d.Boosters
	case "delay":
		list = d.Delays
	case "reverb":
		list = d.Reverbs
	}
	for _, item := range list {
		if strings.EqualFold(item.Name, name) {
			return item.InspiredBy
		}
	}
	return ""
}

func percent(name string, value int) xchange.Param {
	return xchange.Param{
		Name: name, Canonical: cookbook.Canonical(name), Unit: xchange.UnitPercent,
		Value: float64(value), Raw: xchange.RawValue{Value: float64(value), Min: 0, Max: 100, Curve: xchange.CurveLinear},
	}
}

func millis(name string, value int) xchange.Param {
	return xchange.Param{
		Name: name, Canonical: cookbook.Canonical(name), Unit: xchange.UnitMillisecond,
		Value: float64(value), Raw: xchange.RawValue{Value: float64(value), Min: 0, Max: 5000, Curve: xchange.CurveLinear},
	}
}

func seconds(name string, value float64) xchange.Param {
	return xchange.Param{
		Name: name, Canonical: cookbook.Canonical(name), Unit: xchange.UnitSecond,
		Value: value, Raw: xchange.RawValue{Value: value, Min: 0.1, Max: 10, Curve: xchange.CurveLinear},
	}
}

func raw(name string, value int, low, high float64) xchange.Param {
	return xchange.Param{
		Name: name, Canonical: cookbook.Canonical(name), Unit: xchange.UnitRaw,
		Value: float64(value), Raw: xchange.RawValue{Value: float64(value), Min: low, Max: high, Curve: xchange.CurveLinear},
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

func (b *builder) effect(from, model string, on bool, params map[string]float64) string {
	if model == "" || !on {
		return from
	}
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	knobs := make([]xchange.Param, 0, len(keys))
	for _, key := range keys {
		knobs = append(knobs, percent(key, int(params[key])))
	}
	if len(knobs) == 0 {
		knobs = nil
	}
	return b.block(from, xchange.Block{Model: model, Role: xchange.RoleFX, Enabled: true, Params: knobs})
}

func (b *builder) link(from, to string) {
	b.edges = append(b.edges, xchange.Edge{From: from, To: to})
}
