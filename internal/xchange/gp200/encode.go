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

	for _, entry := range report.Entries {
		block, known := blocks[entry.Block]
		if !entry.Matched || entry.Target == "" {
			encoded.Lost = append(encoded.Lost, fmt.Sprintf("%s: %s", entry.Block, reasonOf(entry)))
			continue
		}
		if !known {
			encoded.Lost = append(encoded.Lost, entry.Block+": the neutral preset has no such block")
			continue
		}
		if err := encoded.place(entry, block, taken); err != nil {
			encoded.Lost = append(encoded.Lost, fmt.Sprintf("%s: %v", entry.Block, err))
		}
	}
	if encoded.Spec.Amp == "" {
		return Encoded{}, fmt.Errorf("no amp block could be placed on the GP-200")
	}
	return encoded, nil
}

// place puts one planned block into its fixed GP-200 block, refusing a second
// block where the device has only one.
func (e *Encoded) place(entry plan.Entry, block xchange.Block, taken map[string]bool) error {
	switch xchange.Role(entry.Role) {
	case xchange.RoleAmp:
		if taken["amp"] {
			return fmt.Errorf("the GP-200 has one amp block")
		}
		taken["amp"] = true
		e.Spec.Amp = entry.Target
		params, verbatim := carriedValues(block, entry.Target, entry.Carried)
		e.Spec.AmpParams = params
		e.Verbatim = append(e.Verbatim, verbatim...)
		return nil
	case xchange.RoleCab:
		if taken["cab"] {
			return fmt.Errorf("the GP-200 has one cab block")
		}
		taken["cab"] = true
		e.Spec.Cab = entry.Target
		params, verbatim := carriedValues(block, entry.Target, entry.Carried)
		e.Spec.CabParams = params
		e.Verbatim = append(e.Verbatim, verbatim...)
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
		params, verbatim := carriedValues(block, entry.Target, entry.Carried)
		e.Verbatim = append(e.Verbatim, verbatim...)
		e.Spec.FX = append(e.Spec.FX, device.FXSpec{
			Slot: strings.ToLower(module), Type: entry.Target, Enabled: block.Enabled, Params: params,
		})
		return nil
	default:
		return fmt.Errorf("the GP-200 has no %s block", entry.Role)
	}
}

func reasonOf(entry plan.Entry) string {
	if entry.Reason != "" {
		return entry.Reason
	}
	return "no target model"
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

// carriedValues copies the knobs both devices measure the same way.
func carriedValues(block xchange.Block, target string, carried []string) (map[string]float32, []string) {
	code, ok := device.EffectCode(target)
	if !ok {
		return nil, nil
	}
	defs := device.Params(code)
	byCanon := make(map[string]device.ParamDef, len(defs))
	for _, def := range defs {
		byCanon[cookbook.Canonical(def.Name)] = def
	}

	params := make(map[string]float32, len(carried))
	var verbatim []string
	for _, canonical := range carried {
		param, ok := paramByCanonical(block, canonical)
		if !ok {
			continue
		}
		def, ok := byCanon[canonical]
		if !ok {
			continue
		}
		value, ok := sameUnitValue(param, def)
		if !ok {
			continue
		}
		params[def.Name] = float32(value)
		verbatim = append(verbatim, block.Model+"."+canonical)
	}
	return params, verbatim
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
