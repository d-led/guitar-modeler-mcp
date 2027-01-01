// Package nux decodes a NUX Mighty Plug Pro / Mighty Space preset into the
// neutral preset and encodes a neutral preset back onto the device.
//
// The device's nine chain heads are reorderable but one-per-head, so the
// decode walks the preset's own chain order (the LINK bytes) and keeps every
// head the catalog knows — the bypassed ones included, because they are part
// of the patch.
package nux

import (
	"fmt"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	device "github.com/d-led/guitar-modeler-mcp/internal/nux"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Device is the source identifier a decoded preset carries.
const Device = "nux"

// Decode turns a NUX preset into the neutral preset.
func Decode(p device.Preset) (xchange.Preset, error) {
	preset := xchange.Preset{
		Version:  xchange.CurrentVersion,
		Name:     p.Name,
		Source:   Device,
		TempoBPM: float64(p.Tempo),
		Graph:    graphOf(p),
	}
	if err := preset.Validate(); err != nil {
		return xchange.Preset{}, fmt.Errorf("decode %q: %w", p.Name, err)
	}
	return preset, nil
}

// graphOf builds the neutral chain from the preset's own chain order.
func graphOf(p device.Preset) xchange.Graph {
	c, last := xchange.NewChain()
	for _, head := range p.Chain {
		block, ok := blockAt(p, head)
		if !ok {
			continue
		}
		last = c.Block(last, block)
	}
	return c.Graph(last)
}

// blockAt is the block a head holds, if the catalog knows the model the head
// selects.
func blockAt(p device.Preset, head int) (xchange.Block, bool) {
	h, ok := device.HeadAt(head)
	if !ok {
		return xchange.Block{}, false
	}
	state := p.Heads[h.Index]
	effect, ok := device.EffectOn(h.Key, state.Model)
	if !ok {
		return xchange.Block{}, false
	}
	return xchange.Block{
		Model:   effect.Name,
		BasedOn: device.InspiredBy(effect),
		Role:    roleOf(h.Key, effect),
		Enabled: state.On,
		Params:  paramsOf(p, effect),
	}, true
}

// roleOf is what a block is for in the neutral preset. The amp head holds both
// kinds of amplifier, so its model decides whether the block is a bass amp.
func roleOf(head string, effect device.Effect) xchange.Role {
	switch head {
	case device.HeadCab:
		return xchange.RoleCab
	case device.HeadAmp:
		if device.IsBassAmp(effect.Name) {
			return xchange.RoleBassAmp
		}
		return xchange.RoleAmp
	default:
		return xchange.RoleFX
	}
}

// paramsOf reads the model's knobs from the bytes its catalog entry names.
func paramsOf(p device.Preset, effect device.Effect) []xchange.Param {
	out := make([]xchange.Param, 0, len(effect.Params))
	for _, def := range effect.Params {
		b := p.Byte(def.Slot)
		unit, value := unitValue(def, b)
		out = append(out, xchange.Param{
			Name:      def.Name,
			Canonical: cookbook.Canonical(def.Name),
			Unit:      unit,
			Value:     value,
			Raw:       xchange.RawValue{Value: float64(b), Min: 0, Max: 100, Curve: xchange.CurveLinear},
		})
	}
	return out
}

// unitValue maps a stored payload byte to the physical value and the unit it
// is measured in: percent, dB, ms, Hz or an option index.
func unitValue(def device.ParamDef, b byte) (xchange.Unit, float64) {
	v := def.Value(b)
	switch def.Kind {
	case device.FormatPercent:
		return xchange.UnitPercent, v
	case device.FormatDecibel:
		return xchange.UnitDecibel, v
	case device.FormatTempo:
		return xchange.UnitMillisecond, v * 1000
	case device.FormatHertz, device.FormatHertzLog:
		return xchange.UnitHertz, v
	case device.FormatSwitch:
		return xchange.UnitIndex, v
	}
	return xchange.UnitRaw, v
}
