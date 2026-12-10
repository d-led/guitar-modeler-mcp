// Package mooer decodes a Mooer preset into the neutral preset and encodes a
// planned tone back into one.
//
// A Mooer device keeps a fixed nine-module chain — fx, drive, amp, cab, noise
// gate, EQ, modulation, delay, reverb — one model per module. The GE200 also
// stores its own order for that chain, so the decode follows the stored order
// where the device has one. Knobs are the device's own 0–100 amounts, its
// millisecond delay time, and its selector indices.
package mooer

import (
	"fmt"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	device "github.com/d-led/guitar-modeler-mcp/internal/mooer"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Decode turns a Mooer preset into the neutral preset. The model is required
// because the same stored numbers name different models on different units.
func Decode(model device.Model, p device.Preset) (xchange.Preset, error) {
	preset := xchange.Preset{Version: xchange.CurrentVersion, Name: p.Name, Source: model.Name, Graph: graphOf(model, p)}
	if err := preset.Validate(); err != nil {
		return xchange.Preset{}, fmt.Errorf("decode %q: %w", p.Name, err)
	}
	return preset, nil
}

func graphOf(model device.Model, p device.Preset) xchange.Graph {
	c, last := xchange.NewChain()
	for _, module := range chainOrder(model, p) {
		block, ok := blockOf(model, p, module)
		if !ok {
			continue
		}
		last = c.Block(last, block)
	}
	return c.Graph(last)
}

// chainOrder is the order the device plays its modules in: the stored order on
// a device that reorders the chain, the catalog's fixed order otherwise.
func chainOrder(model device.Model, p device.Preset) []string {
	if !model.ReordersChain() {
		return model.ModuleOrder
	}
	out := make([]string, 0, len(p.ChainOrder))
	for _, id := range p.ChainOrder {
		if int(id) < 1 || int(id) > len(model.ModuleOrder) {
			continue
		}
		out = append(out, model.ModuleOrder[id-1])
	}
	return out
}

// blockOf names one module's model and knobs, or nothing when the module is off
// or holds no model the catalog knows. A module keeps its remembered type while
// it is off, so the switched-off ones are not blocks: what plays is the preset.
func blockOf(model device.Model, p device.Preset, module string) (xchange.Block, bool) {
	enabled, typeID := moduleState(p, module)
	if !enabled {
		return xchange.Block{}, false
	}
	name := model.EffectName(module, typeID)
	if name == "" {
		return xchange.Block{}, false
	}
	return xchange.Block{
		Model:   name,
		BasedOn: inspiredBy(model, module, name),
		Role:    roleOf(module, name),
		Enabled: true,
		Params:  paramsOf(model, p, module, typeID),
	}, true
}

// moduleState reports whether a module plays and which model it holds.
func moduleState(p device.Preset, module string) (enabled bool, typeID uint8) {
	switch module {
	case "fx":
		return p.FX.Enabled, p.FX.Type
	case "od":
		return p.Drive.Enabled, p.Drive.Type
	case "amp":
		return p.Amp.Enabled, p.Amp.Type
	case "cab":
		return p.Cab.Enabled, p.Cab.Type
	case "ns":
		return p.NoiseGate.Enabled, p.NoiseGate.Type
	case "eq":
		return p.EQ.Enabled, p.EQ.Type
	case "mod":
		return p.Mod.Enabled, p.Mod.Type
	case "delay":
		return p.Delay.Enabled, p.Delay.Type
	case "reverb":
		return p.Reverb.Enabled, p.Reverb.Type
	}
	return false, 0
}

// roleOf is what a module is for in the neutral preset: the amp and the cab are
// their own roles, every other module is an effect. A model that stands for a
// bass amplifier is a bass amp, because the AMP module holds both kinds.
func roleOf(module, name string) xchange.Role {
	switch module {
	case "amp":
		if device.IsBassAmp(name) {
			return xchange.RoleBassAmp
		}
		return xchange.RoleAmp
	case "cab":
		return xchange.RoleCab
	}
	return xchange.RoleFX
}

// inspiredBy resolves the real hardware a model emulates, "" when the catalog
// does not document it.
func inspiredBy(model device.Model, module, name string) string {
	based, _ := model.InspiredFX(module, name)
	if module == "amp" {
		based, _ = model.InspiredAmp(name)
	}
	if module == "cab" {
		based, _ = model.InspiredCab(name)
	}
	return based
}

// paramsOf reads a module's knobs into neutral parameters, from the table of the
// knobs the device really stores: the GE100 Pro keeps LOW CUT, HIGH CUT, ROOM and
// four delay knobs where the shared layout names other ones, and reading those
// numbers as the shared knobs would invent values the device never showed.
func paramsOf(model device.Model, p device.Preset, module string, effect uint8) []xchange.Param {
	fields := knobFields(model, module, effect)
	out := make([]xchange.Param, 0, len(fields))
	for _, f := range fields {
		out = append(out, param(f, f.load(p)))
	}
	return out
}

// param is one knob in the neutral form, keeping the device's own stored number
// alongside the physical value. A selector's option list is not in the catalog,
// so its raw scale records only the stored index.
func param(f field, value float64) xchange.Param {
	raw := xchange.RawValue{Value: value, Min: 0, Max: value, Curve: xchange.CurveLinear}
	switch f.unit {
	case xchange.UnitPercent:
		raw.Max = 100
	case xchange.UnitMillisecond:
		raw.Max = 65535
	}
	return xchange.Param{
		Name: f.label, Canonical: cookbook.Canonical(f.label), Unit: f.unit, Value: value,
		Raw: raw,
	}
}
