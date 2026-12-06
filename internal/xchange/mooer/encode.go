package mooer

import (
	"fmt"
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
}

// Encode builds a Mooer design spec from a neutral preset and the plan made for
// it. Every module holds one model, so a second amp, cab or effect in a module
// that is already taken is reported instead of overwriting the first.
func Encode(model device.Model, p xchange.Preset, report plan.Report) (Encoded, error) {
	if !strings.EqualFold(report.Target, model.Name) {
		return Encoded{}, fmt.Errorf("the plan targets %q, this encoder writes %q", report.Target, model.Name)
	}
	blocks := plan.BlocksByModel(p)
	e := Encoded{Spec: device.Spec{Name: p.Name}}
	taken := map[string]bool{}

	for _, entry := range report.Entries {
		block, known := blocks[entry.Block]
		if !entry.Matched || entry.Target == "" {
			e.Lost = append(e.Lost, fmt.Sprintf("%s: %s", entry.Block, entry.ReasonText()))
			continue
		}
		if !known {
			e.Lost = append(e.Lost, entry.Block+": not in the neutral preset")
			continue
		}
		if err := e.place(model, entry, block, taken); err != nil {
			e.Lost = append(e.Lost, fmt.Sprintf("%s: %v", entry.Block, err))
		}
	}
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
		k := xchange.Carry(block, entry.Carried)
		e.Spec.Amp = entry.Target
		e.Spec.AmpParams = carried("amp", k)
		e.noteVerbatim(block, "amp", k)
		return nil
	case xchange.RoleCab:
		if taken["cab"] {
			return fmt.Errorf("the %s has one cab", model.Display)
		}
		taken["cab"] = true
		k := xchange.Carry(block, entry.Carried)
		e.Spec.Cab = entry.Target
		e.Spec.CabParams = carried("cab", k)
		e.noteVerbatim(block, "cab", k)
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
	k := xchange.Carry(block, entry.Carried)
	e.Spec.FX = append(e.Spec.FX, device.FXSpec{
		Module: module, Type: entry.Target, Enabled: block.Enabled, Params: carried(module, k),
	})
	e.noteVerbatim(block, module, k)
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

// carried copies the knobs whose unit the target module's field is measured in.
func carried(module string, k xchange.Knobs) device.Params {
	out := make(device.Params, len(k))
	for _, f := range moduleKnobs[module] {
		knob, ok := k[canonicalOf(f)]
		if !ok || knob.Unit != f.unit {
			continue
		}
		out[f.key] = knob.Value
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// noteVerbatim records the knobs that travelled at their own value.
func (e *Encoded) noteVerbatim(block xchange.Block, module string, k xchange.Knobs) {
	for _, f := range moduleKnobs[module] {
		if knob, ok := k[canonicalOf(f)]; ok && knob.Unit == f.unit {
			e.Verbatim = append(e.Verbatim, block.Model+"."+f.label)
		}
	}
}
