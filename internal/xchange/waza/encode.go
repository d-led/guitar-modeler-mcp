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
	Spec device.Spec
	Lost []string // blocks with no target model, or no free block on the device
	// sharedLists says the source and the target count the same catalogues, so a
	// selector index means the same entry on both.
	sharedLists bool
	Verbatim    []string // "block.knob" values copied because both sides use the unit
}

// Encode builds a Waza Air spec from a neutral preset and the plan made for it.
// The Air has one booster, one MOD, one FX, one delay and one reverb block, and
// no cabinet model, so those are what a conversion can and cannot fill.
func Encode(p xchange.Preset, report plan.Report) (Encoded, error) {
	if report.Target != Device {
		return Encoded{}, fmt.Errorf("the plan targets %q, this encoder writes %q", report.Target, Device)
	}
	blocks := plan.BlocksByModel(p)
	e := Encoded{Spec: device.Spec{Name: p.Name}, sharedLists: report.SharedLists}
	taken := map[string]bool{}

	e.Lost = append(e.Lost, plan.Apply(report, blocks, func(entry plan.Entry, block xchange.Block) error {
		return e.place(entry, block, taken)
	})...)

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
	k, lost := xchange.CarryForWith(block, entry.Carried, e.sharedLists, whyTarget(entry.Target))
	e.Lost = append(e.Lost, lost...)
	e.Spec.Amp = entry.Target
	e.Spec.Gain = intOf(k, "gain")
	if volume, ok := k.AmpOutput(); ok {
		e.Spec.Volume = volume
	}
	e.Spec.Bass = intOf(k, "bass")
	e.Spec.Middle = intOf(k, "mid")
	e.Spec.Treble = intOf(k, "treble")
	e.Spec.Presence = intOf(k, "presence")
	e.noteKnobs(block, entry.Target, "amp", k)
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
	k, lost := xchange.CarryForWith(block, entry.Carried, e.sharedLists, whyTarget(entry.Target))
	e.Lost = append(e.Lost, lost...)
	e.fillFamily(family, entry.Target, k)
	e.noteKnobs(block, entry.Target, family, k)
	return nil
}

func (e *Encoded) fillFamily(family, target string, k xchange.Knobs) {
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

func intOf(k xchange.Knobs, canonical string) int {
	knob, ok := k[canonical]
	if ok && knob.Unit != xchange.UnitSecond {
		return int(math.Round(knob.Value))
	}
	return 0
}

func floatOf(k xchange.Knobs, canonical string) float64 {
	value, _ := k.Measure(canonical, xchange.UnitSecond)
	return value
}

func blockParams(k xchange.Knobs) map[string]float64 {
	out := make(map[string]float64, len(k))
	for canonical, v := range k {
		out[canonical] = v.Value
	}
	return out
}

// noteKnobs divides a block's carried values the way the block's family plays
// them: the ones it has a knob for are copied at their value, and the rest are
// named with the reason the knob gave, so a report never calls a value copied by a
// block that ignored it.
// noteKnobs records the values that travelled as they stood and the ones the
// target block could not take. The reason is looked up on the TARGET model: the
// source's name is not in the Air's own tables, so asking with it would answer
// "no knob there takes it" about a knob the block does have.
func (e *Encoded) noteKnobs(block xchange.Block, target, family string, k xchange.Knobs) {
	used := usedBy(family, k)
	verbatim := make(xchange.Knobs, len(used))
	for _, canonical := range used {
		verbatim[canonical] = k[canonical]
	}
	e.Verbatim = append(e.Verbatim, verbatim.Names(block)...)
	e.Lost = append(e.Lost, xchange.UnplacedValuesBecause(block.Model, k, used, whyTarget(target))...)
}

// whyTarget answers, for a value the target block cannot take, whether the block
// has a knob that measures the same thing in another unit.
func whyTarget(target string) func(canonical string, value xchange.Knob) (string, bool) {
	return func(canonical string, value xchange.Knob) (string, bool) {
		return whyNot(target, canonical, value)
	}
}
