package waza

import (
	"fmt"
	"math"

	device "github.com/d-led/guitar-modeler-mcp/internal/waza"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/plan"
)

// Encoded is a Waza Air spec built from a neutral preset and its plan, plus
// what the device could not take.
type Encoded struct {
	Spec     device.Spec
	Lost     []string // blocks with no target model, or no free block on the device
	Verbatim []string // "block.knob" values copied because both sides use the unit
}

// Encode builds a Waza Air spec from a neutral preset and the plan made for it.
// The Air has one booster, one MOD, one FX, one delay and one reverb block, and
// no cabinet model, so those are what a conversion can and cannot fill.
func Encode(p xchange.Preset, report plan.Report) (Encoded, error) {
	if report.Target != Device {
		return Encoded{}, fmt.Errorf("the plan targets %q, this encoder writes %q", report.Target, Device)
	}
	blocks := blocksByModel(p)
	e := Encoded{Spec: device.Spec{Name: p.Name}}
	taken := map[string]bool{}

	for _, entry := range report.Entries {
		block, known := blocks[entry.Block]
		if !entry.Matched || entry.Target == "" {
			e.Lost = append(e.Lost, fmt.Sprintf("%s: %s", entry.Block, reasonOf(entry)))
			continue
		}
		if !known {
			e.Lost = append(e.Lost, entry.Block+": not in the neutral preset")
			continue
		}
		if err := e.place(entry, block, taken); err != nil {
			e.Lost = append(e.Lost, fmt.Sprintf("%s: %v", entry.Block, err))
		}
	}
	if e.Spec.Amp == "" {
		return Encoded{}, fmt.Errorf("no amp block could be placed on the Waza Air")
	}
	return e, nil
}

func (e *Encoded) place(entry plan.Entry, block xchange.Block, taken map[string]bool) error {
	switch xchange.Role(entry.Role) {
	case xchange.RoleAmp, xchange.RoleBassAmp:
		if taken["amp"] {
			return fmt.Errorf("the Waza Air has one amp")
		}
		taken["amp"] = true
		e.placeAmp(entry, block)
		return nil
	case xchange.RoleCab:
		return fmt.Errorf("the Waza Air has no cabinet model")
	case xchange.RoleFX:
		return e.placeFX(entry, block, taken)
	default:
		return fmt.Errorf("the Waza Air has no %s block", entry.Role)
	}
}

func (e *Encoded) placeAmp(entry plan.Entry, block xchange.Block) {
	k := knobs(block, entry.Carried)
	e.Spec.Amp = entry.Target
	e.Spec.Gain = intOf(k, "gain")
	e.Spec.Volume = intOf(k, "level")
	e.Spec.Bass = intOf(k, "bass")
	e.Spec.Middle = intOf(k, "mid")
	e.Spec.Treble = intOf(k, "treble")
	e.Spec.Presence = intOf(k, "presence")
	e.noteVerbatim(block, k)
}

func (e *Encoded) placeFX(entry plan.Entry, block xchange.Block, taken map[string]bool) error {
	family := familyOf(device.Default(), entry.Target)
	if family == "" {
		return fmt.Errorf("%q is not a Waza Air effect", entry.Target)
	}
	// The MOD and FX blocks share one catalog: fill MOD first, then FX.
	if family == "mod" && taken["mod"] && !taken["fx"] {
		family = "fx"
	}
	if taken[family] {
		return fmt.Errorf("the Waza Air's %s block is taken", family)
	}
	taken[family] = true
	k := knobs(block, entry.Carried)
	e.fillFamily(family, entry.Target, k)
	e.noteVerbatim(block, k)
	return nil
}

func (e *Encoded) fillFamily(family, target string, k map[string]knobValue) {
	on := true
	switch family {
	case "booster":
		e.Spec.Booster = target
		e.Spec.BoosterOn = &on
		e.Spec.BoosterDrive = intOf(k, "gain")
		e.Spec.BoosterBottom = intOf(k, "bottom")
		e.Spec.BoosterTone = intOf(k, "tone")
		e.Spec.BoosterSoloLevel = intOf(k, "solo level")
		e.Spec.BoosterLevel = intOf(k, "level")
		e.Spec.BoosterDirectMix = intOf(k, "mix")
	case "mod", "fx":
		params := blockParams(k)
		if family == "mod" {
			e.Spec.Mod = target
			e.Spec.ModOn = &on
			e.Spec.ModParams = params
		} else {
			e.Spec.FX = target
			e.Spec.FXOn = &on
			e.Spec.FXParams = params
		}
	case "delay":
		e.Spec.Delay = target
		e.Spec.DelayOn = &on
		e.Spec.DelayTime = intOf(k, "time")
		e.Spec.DelayFeedback = intOf(k, "feedback")
		e.Spec.DelayLevel = intOf(k, "level")
		e.Spec.DelayDirectMix = intOf(k, "mix")
	case "reverb":
		e.Spec.Reverb = target
		e.Spec.ReverbOn = &on
		e.Spec.ReverbTime = floatOf(k, "time")
		e.Spec.ReverbPreDelay = intOf(k, "predelay")
		e.Spec.ReverbLevel = intOf(k, "level")
		e.Spec.ReverbDirectMix = intOf(k, "mix")
	}
}

// familyOf names the Waza Air block an effect belongs to.
func familyOf(d device.Device, name string) string {
	for _, family := range []struct {
		key   string
		items []device.Item
	}{{"booster", d.Boosters}, {"mod", d.ModFX}, {"delay", d.Delays}, {"reverb", d.Reverbs}} {
		for _, item := range family.items {
			if item.Name == name {
				return family.key
			}
		}
	}
	return ""
}

// knobValue keeps a copied knob's unit so a rounded value can only land on a
// knob measured the same way.
type knobValue struct {
	value float64
	unit  xchange.Unit
}

func knobs(block xchange.Block, carried []string) map[string]knobValue {
	out := make(map[string]knobValue, len(carried))
	for _, canonical := range carried {
		for _, p := range block.Params {
			if p.Canonical != canonical {
				continue
			}
			switch p.Unit {
			case xchange.UnitPercent, xchange.UnitMillisecond, xchange.UnitSecond, xchange.UnitRaw:
				out[canonical] = knobValue{value: p.Value, unit: p.Unit}
			}
			break
		}
	}
	return out
}

func intOf(k map[string]knobValue, canonical string) int {
	if v, ok := k[canonical]; ok && v.unit != xchange.UnitSecond {
		return int(math.Round(v.value))
	}
	return 0
}

func floatOf(k map[string]knobValue, canonical string) float64 {
	if v, ok := k[canonical]; ok && v.unit == xchange.UnitSecond {
		return v.value
	}
	return 0
}

func blockParams(k map[string]knobValue) map[string]float64 {
	out := make(map[string]float64, len(k))
	for canonical, v := range k {
		out[canonical] = v.value
	}
	return out
}

func (e *Encoded) noteVerbatim(block xchange.Block, k map[string]knobValue) {
	for canonical := range k {
		e.Verbatim = append(e.Verbatim, block.Model+"."+canonical)
	}
}

func reasonOf(entry plan.Entry) string {
	if entry.Reason != "" {
		return entry.Reason
	}
	return "no target model"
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
