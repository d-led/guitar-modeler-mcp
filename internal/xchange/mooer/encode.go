package mooer

import (
	"fmt"
	"math"
	"strings"

	device "github.com/d-led/guitar-modeler-mcp/internal/mooer"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/plan"
)

// Encoded is a Mooer design spec built from a neutral preset and its plan, plus
// what the device could not take.
type Encoded struct {
	Spec     device.Spec
	Lost     []string // blocks with no target model, or no free module on the device
	Verbatim []string // "block.knob" values copied because both sides use the unit
	// sharedLists says the source and the target count the same catalogues, so a
	// selector index means the same entry on both.
	sharedLists bool
}

// Encode builds a Mooer design spec from a neutral preset and the plan made for
// it. Every module holds one model, so a second amp, cab or effect in a module
// that is already taken is reported instead of overwriting the first.
func Encode(model device.Model, p xchange.Preset, report plan.Report) (Encoded, error) {
	if !strings.EqualFold(report.Target, model.Name) {
		return Encoded{}, fmt.Errorf("the plan targets %q, this encoder writes %q", report.Target, model.Name)
	}
	blocks := plan.BlocksByModel(p)
	e := Encoded{Spec: device.Spec{Name: p.Name}, sharedLists: report.SharedLists}
	taken := map[string]bool{}

	e.Lost = append(e.Lost, plan.Apply(report, blocks, func(entry plan.Entry, block xchange.Block) error {
		return e.place(model, entry, block, taken)
	})...)

	if e.Spec.Amp == "" {
		return Encoded{}, fmt.Errorf("no amp block could be placed on the %s", model.Display)
	}
	return e, nil
}

func (e *Encoded) place(model device.Model, entry plan.Entry, block xchange.Block, taken map[string]bool) error {
	switch xchange.Role(entry.Role) {
	case xchange.RoleAmp, xchange.RoleBassAmp:
		if taken["amp"] {
			return fmt.Errorf("the %s has one amp", model.Display)
		}
		taken["amp"] = true
		e.Spec.Amp = entry.Target
		e.Spec.AmpParams = e.carryOnto(model, "amp", block, entry)
		return nil
	case xchange.RoleCab:
		if taken["cab"] {
			return fmt.Errorf("the %s has one cab", model.Display)
		}
		taken["cab"] = true
		e.Spec.Cab = entry.Target
		e.Spec.CabParams = e.carryOnto(model, "cab", block, entry)
		return nil
	case xchange.RoleFX:
		return e.placeFX(model, entry, block, taken)
	default:
		return fmt.Errorf("the %s has no %s block", model.Display, entry.Role)
	}
}

// placeFX puts an effect into the module whose catalog lists it.
func (e *Encoded) placeFX(model device.Model, entry plan.Entry, block xchange.Block, taken map[string]bool) error {
	module, ok := moduleFor(model, entry.Target)
	if !ok {
		return fmt.Errorf("%q is not a %s effect", entry.Target, model.Display)
	}
	if taken[module] {
		return fmt.Errorf("the %s's %s block is taken", model.Display, module)
	}
	taken[module] = true
	e.Spec.FX = append(e.Spec.FX, device.FXSpec{
		Module: module, Type: entry.Target, Enabled: block.Enabled,
		Params: e.carryOnto(model, module, block, entry),
	})
	return nil
}

// moduleFor names the module whose catalog lists an effect.
func moduleFor(model device.Model, name string) (string, bool) {
	for _, module := range model.ModuleOrder {
		if module == "amp" || module == "cab" {
			continue
		}
		if _, ok := model.EffectIndex(module, name); ok {
			return module, true
		}
	}
	return "", false
}

// carryOnto puts a planned block's knobs onto the target module and says which
// values stayed behind: a knob the module has not got, or one measured
// differently, or a knob the model stores its own way - the GE100 Pro's cab has
// no mic knob at all, so a mic read off another unit is named rather than lost in
// silence.
func (e *Encoded) carryOnto(model device.Model, module string, block xchange.Block, entry plan.Entry) device.Params {
	why := whyNotField(model, module, entry.Target)
	k, lost := xchange.CarryForWith(block, entry.Carried, e.sharedLists, why)
	e.Lost = append(e.Lost, lost...)
	params, placed := carried(model, module, entry.Target, k)
	e.Lost = append(e.Lost, xchange.UnplacedValuesBecause(block.Model, k, placed, why)...)
	e.noteVerbatim(model, block, module, entry.Target, k)
	return params
}

// whyNotField names the module field that measures a value in another unit. The
// Mooer's own table says what each field counts, so a time in seconds handed to
// a millisecond knob can say so instead of claiming the module has no such knob.
func whyNotField(model device.Model, module, target string) func(string, xchange.Knob) (string, bool) {
	effect, _ := model.EffectIndex(module, target)
	fields := knobFields(model, module, effect)
	return func(canonical string, value xchange.Knob) (string, bool) {
		for _, f := range fields {
			if canonicalOf(f) != canonical {
				continue
			}
			if f.unit == value.Unit {
				return "", false
			}
			return xchange.WhyNotKnob(f.label, f.unit, value.Unit), true
		}
		return "", false
	}
}

// carried copies the knobs whose unit the target module's field is measured in,
// and names the ones it placed so the caller can report the rest.
func carried(model device.Model, module, target string, k xchange.Knobs) (device.Params, []string) {
	effect, _ := model.EffectIndex(module, target)
	out := make(device.Params, len(k))
	var placed []string
	for _, f := range knobFields(model, module, effect) {
		knob, ok := k[canonicalOf(f)]
		if !ok || knob.Unit != f.unit {
			continue
		}
		// The Mooer counts every amount in whole percent steps, so a value the
		// plan computed between steps is written as the nearest one the device
		// can play - rounding, never the silent truncation a bare cast makes.
		out[f.key] = math.Round(knob.Value)
		placed = append(placed, canonicalOf(f))
	}
	if len(out) == 0 {
		return nil, placed
	}
	return out, placed
}

// noteVerbatim records the knobs that travelled at their own value.
func (e *Encoded) noteVerbatim(model device.Model, block xchange.Block, module, target string, k xchange.Knobs) {
	effect, _ := model.EffectIndex(module, target)
	for _, f := range knobFields(model, module, effect) {
		if knob, ok := k[canonicalOf(f)]; ok && knob.Unit == f.unit {
			e.Verbatim = append(e.Verbatim, block.Model+"."+f.label)
		}
	}
}
