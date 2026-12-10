package gp200

import (
	"fmt"
	"math"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	device "github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/plan"
)

// Encoded is a GP-200 spec built from a neutral preset and its plan, plus what
// the device could not take.
type Encoded struct {
	Spec     device.Spec
	Lost     []string // blocks that had no block, or no free one, on the GP-200
	Verbatim []string // knobs copied at their value because the units matched
}

// Encode builds a GP-200 spec from a neutral preset and the plan made for it.
// A knob value travels only when both devices measure it the same way (percent
// to percent, ms to ms, Hz to Hz, option index to option index); otherwise the
// target block keeps its own default and the value is not pretended.
func Encode(p xchange.Preset, report plan.Report) (Encoded, error) {
	if report.Target != Device {
		return Encoded{}, fmt.Errorf("the plan targets %q, this encoder writes %q", report.Target, Device)
	}
	blocks := blocksByModel(p)
	encoded := Encoded{Spec: device.Spec{Name: p.Name, Tempo: tempoOr(p.TempoBPM, 120)}}
	taken := map[string]bool{}

	encoded.Lost = append(encoded.Lost, plan.Apply(report, blocks, func(entry plan.Entry, block xchange.Block) error {
		return encoded.place(entry, block, taken)
	})...)

	if encoded.Spec.Amp == "" {
		return Encoded{}, fmt.Errorf("no amp block could be placed on the GP-200")
	}
	return encoded, nil
}

// place puts one planned block into its fixed GP-200 block, refusing a second
// block where the device has only one.
func (e *Encoded) place(entry plan.Entry, block xchange.Block, taken map[string]bool) error {
	switch xchange.Role(entry.Role) {
	case xchange.RoleAmp, xchange.RoleBassAmp: // the one amp block holds both kinds
		if taken["amp"] {
			return fmt.Errorf("the GP-200 has one amp block")
		}
		taken["amp"] = true
		e.Spec.Amp = entry.Target
		params, verbatim, lost := carriedValues(block, entry.Target, entry.Carried)
		e.Spec.AmpParams = params
		e.Verbatim = append(e.Verbatim, verbatim...)
		e.Lost = append(e.Lost, lost...)
		return nil
	case xchange.RoleCab:
		if taken["cab"] {
			return fmt.Errorf("the GP-200 has one cab block")
		}
		taken["cab"] = true
		e.Spec.Cab = entry.Target
		params, verbatim, lost := carriedValues(block, entry.Target, entry.Carried)
		e.Spec.CabParams = params
		e.Verbatim = append(e.Verbatim, verbatim...)
		e.Lost = append(e.Lost, lost...)
		return nil
	case xchange.RoleFX:
		module, ok := moduleOf(entry.Target)
		if !ok {
			return fmt.Errorf("%q is not a GP-200 effect", entry.Target)
		}
		if taken[module] {
			return fmt.Errorf("the %s block is taken", module)
		}
		taken[module] = true
		params, verbatim, lost := carriedValues(block, entry.Target, entry.Carried)
		e.Verbatim = append(e.Verbatim, verbatim...)
		e.Lost = append(e.Lost, lost...)
		e.Spec.FX = append(e.Spec.FX, device.FXSpec{
			Slot: strings.ToLower(module), Type: entry.Target, Enabled: block.Enabled, Params: params,
		})
		return nil
	default:
		return fmt.Errorf("the GP-200 has no %s block", entry.Role)
	}
}

func tempoOr(bpm, fallback float64) uint16 {
	if bpm <= 0 {
		return uint16(fallback)
	}
	return uint16(math.Round(bpm))
}

// moduleOf resolves an effect name to the GP-200 module that carries it.
func moduleOf(name string) (string, bool) {
	code, ok := device.EffectCode(name)
	if !ok {
		return "", false
	}
	for _, e := range device.Effects() {
		if e.Code == code {
			return e.Module, true
		}
	}
	return "", false
}

// Carries reports whether a GP-200 model's own knob takes a value as it stands,
// which is the test the writer applies: a chooser asks before it picks a model,
// so a measured time lands on a delay that plays it.
func Carries(target string, param xchange.Param) bool {
	code, ok := device.EffectCode(target)
	if !ok {
		return false
	}
	def, ok := paramDef(code, param.Canonical)
	if !ok {
		return false
	}
	_, ok = sameUnitValue(param, def)
	return ok
}

// paramDef is the model's knob for a canonical name.
func paramDef(code uint32, canonical string) (device.ParamDef, bool) {
	for _, def := range device.Params(code) {
		if cookbook.Canonical(def.Name) == canonical {
			return def, true
		}
	}
	return device.ParamDef{}, false
}

// carriedValues copies the knobs both devices measure the same way, calculates a
// measured level into the percentage a knob means, and names every value that has
// no knob to land on rather than dropping it in silence.
func carriedValues(block xchange.Block, target string, carried []string) (map[string]float32, []string, []string) {
	code, ok := device.EffectCode(target)
	if !ok {
		return nil, nil, nil
	}

	params := make(map[string]float32, len(carried))
	var verbatim, lost []string
	for _, canonical := range carried {
		param, ok := paramByCanonical(block, canonical)
		if !ok {
			continue
		}
		def, ok := paramDef(code, canonical)
		if !ok {
			continue
		}
		value, ok := sameUnitValue(param, def)
		if !ok {
			lost = append(lost, xchange.UnplacedBecause(block.Model, canonical,
				xchange.Knob{Value: param.Value, Unit: param.Unit}, refusal(param, def)))
			continue
		}
		params[def.Name] = float32(value)
		verbatim = append(verbatim, block.Model+"."+canonical)
	}
	return params, verbatim, lost
}

// refusal says why a knob did not take a value: it is measured differently, or the
// value is outside what the knob offers. A knob that exists but cannot go that low
// is not the same news as a knob that does not exist.
func refusal(p xchange.Param, def device.ParamDef) string {
	if unit := device.ParamUnit(def); unit == "" {
		return fmt.Sprintf("its %s knob is a knob position, not %s", def.Name, p.Unit)
	} else if !unitAgrees(p, def) {
		return fmt.Sprintf("its %s knob is a %s, not %s", def.Name, unit, p.Unit)
	}
	return fmt.Sprintf("its %s knob takes %s to %s %s", def.Name,
		xchange.ReadableValue(def.Min), xchange.ReadableValue(def.Max), device.ParamUnit(def))
}

func paramByCanonical(block xchange.Block, canonical string) (xchange.Param, bool) {
	for _, p := range block.Params {
		if p.Canonical == canonical {
			return p, true
		}
	}
	return xchange.Param{}, false
}

// sameUnitValue copies a value when the source unit is the one the target knob
// is measured in; a unitless source travels as its dial position on a percent
// knob.
func sameUnitValue(p xchange.Param, def device.ParamDef) (float64, bool) {
	if p.Unit == xchange.UnitRaw {
		position, ok := p.Position()
		if !ok || !percentKnob(def) {
			return 0, false
		}
		return def.Min + position*(def.Max-def.Min), true
	}
	// A level in decibels is the fraction a percentage knob means: minus 6 dB per
	// repeat is half the signal back, so the knob sits at 50.
	if p.Unit == xchange.UnitDecibel && percentKnob(def) && xchange.IsLevelKnob(p.Canonical) {
		return math.Min(def.Max, math.Max(def.Min, xchange.PercentOfDecibel(p.Value))), true
	}
	if !unitAgrees(p, def) || p.Value < def.Min || p.Value > def.Max {
		return 0, false
	}
	return p.Value, true
}

// unitAgrees reports whether the source unit is the unit the target knob uses.
func unitAgrees(p xchange.Param, def device.ParamDef) bool {
	switch p.Unit {
	case xchange.UnitPercent:
		return percentKnob(def)
	case xchange.UnitMillisecond:
		return device.ParamUnit(def) == "ms"
	case xchange.UnitHertz:
		return device.ParamUnit(def) == "Hz"
	case xchange.UnitIndex:
		return len(def.Options) > 0 && p.Value <= float64(len(def.Options)-1)
	default:
		return false
	}
}

func percentKnob(def device.ParamDef) bool {
	return def.Min >= 0 && def.Max <= 100 && def.Step > 0
}

func blocksByModel(p xchange.Preset) map[string]xchange.Block {
	out := make(map[string]xchange.Block, len(p.Graph.Nodes))
	for _, n := range p.Graph.Nodes {
		if n.Kind != xchange.KindBlock || n.Block == nil {
			continue
		}
		if _, ok := out[n.Block.Model]; !ok {
			out[n.Block.Model] = *n.Block
		}
	}
	return out
}
