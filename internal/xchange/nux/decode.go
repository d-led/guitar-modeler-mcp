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
	return DecodeWith(device.Mighty, p)
}

// DecodeWith turns a Mighty-family payload into the neutral preset through the
// catalog of the unit it came off. The chain is walked in the preset's own
// order and every head the catalog knows is kept — the bypassed ones included,
// because they are part of the patch. A unit whose payload carries no chain
// order is read in its factory order.
func DecodeWith(t Tables, p device.Preset) (xchange.Preset, error) {
	preset := xchange.Preset{
		Version:  xchange.CurrentVersion,
		Name:     p.Name,
		Source:   Device,
		TempoBPM: float64(p.Tempo),
		Graph:    graphOf(t, p),
	}
	if err := preset.Validate(); err != nil {
		return xchange.Preset{}, fmt.Errorf("decode %q: %w", p.Name, err)
	}
	return preset, nil
}

// graphOf builds the neutral chain from the preset's own chain order.
func graphOf(t Tables, p device.Preset) xchange.Graph {
	c, last := xchange.NewChain()
	for _, head := range p.Chain {
		block, ok := blockAt(t, p, head)
		if !ok {
			continue
		}
		last = c.Block(last, block)
	}
	return c.Graph(last)
}

// blockAt is the block a head holds, if the catalog knows the model the head
// selects.
func blockAt(t Tables, p device.Preset, head int) (xchange.Block, bool) {
	h, ok := t.HeadAt(head)
	if !ok {
		return xchange.Block{}, false
	}
	state := p.Heads[h.Index]
	effect, ok := t.EffectOn(h.Key, state.Model)
	if !ok {
		return xchange.Block{}, false
	}
	return xchange.Block{
		Model:   effect.Name,
		BasedOn: t.InspiredBy(effect),
		Role:    roleOf(t, h.Key, effect),
		Enabled: state.On,
		Params:  paramsOf(p, effect),
	}, true
}

// roleOf is what a block is for in the neutral preset. The amp head holds both
// kinds of amplifier, so its model decides whether the block is a bass amp.
func roleOf(t Tables, head string, effect device.Effect) xchange.Role {
	switch head {
	case device.HeadCab:
		return xchange.RoleCab
	case device.HeadAmp:
		if t.IsBassAmp(effect.Name) {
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
