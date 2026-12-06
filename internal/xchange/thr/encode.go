package thr

import (
	"fmt"
	"math"

	device "github.com/d-led/guitar-modeler-mcp/internal/thr"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/plan"
)

// Encoded is a THR spec built from a neutral preset and its plan, plus what the
// device could not take.
type Encoded struct {
	Spec     device.Spec
	Lost     []string // blocks with no target model, or no free block on the device
	Verbatim []string // "block.knob" values copied because both sides use the unit
}

// Encode builds a THR spec from a neutral preset and the plan made for it. The
// device has one block per family, so a second amp, modulation, echo, reverb,
// compressor or gate is reported instead of overwriting the first.
func Encode(p xchange.Preset, report plan.Report) (Encoded, error) {
	if report.Target != Device {
		return Encoded{}, fmt.Errorf("the plan targets %q, this encoder writes %q", report.Target, Device)
	}
	blocks := blocksByModel(p)
	e := Encoded{Spec: device.NewSpec()}
	e.Spec.Name = p.Name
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
		return Encoded{}, fmt.Errorf("no amp block could be placed on the THR")
	}
	return e, nil
}

func (e *Encoded) place(entry plan.Entry, block xchange.Block, taken map[string]bool) error {
	switch xchange.Role(entry.Role) {
	case xchange.RoleAmp, xchange.RoleBassAmp:
		if taken["amp"] {
			return fmt.Errorf("the THR has one amp")
		}
		taken["amp"] = true
		e.placeAmp(entry, block)
		return nil
	case xchange.RoleCab:
		if taken["cab"] {
			return fmt.Errorf("the THR has one cab")
		}
		taken["cab"] = true
		e.Spec.Cab = entry.Target
		return nil
	case xchange.RoleFX:
		return e.placeFX(entry, block, taken)
	default:
		return fmt.Errorf("the THR has no %s block", entry.Role)
	}
}

func (e *Encoded) placeAmp(entry plan.Entry, block xchange.Block) {
	k := knobs(block, entry.Carried)
	e.Spec.Amp = entry.Target
	e.Spec.AmpParams = device.AmpParams{
		Gain:   percentOf(k, "gain"),
		Master: percentOf(k, "master"),
		Bass:   percentOf(k, "bass"),
		Mid:    percentOf(k, "mid"),
		Treble: percentOf(k, "treble"),
	}
	e.noteVerbatim(block, k)
}

// placeFX routes an effect to the THR family that holds it.
func (e *Encoded) placeFX(entry plan.Entry, block xchange.Block, taken map[string]bool) error {
	family := familyOf(device.Default(), entry.Target)
	if family == "" {
		return fmt.Errorf("%q is not a THR effect", entry.Target)
	}
	if taken[family] {
		return fmt.Errorf("the THR's %s block is taken", family)
	}
	taken[family] = true
	k := knobs(block, entry.Carried)
	e.fillFamily(family, entry.Target, k)
	e.noteVerbatim(block, k)
	return nil
}

func (e *Encoded) fillFamily(family, target string, k map[string]knobValue) {
	switch family {
	case "comp":
		e.Spec.Compressor = true
		e.Spec.CompParams = device.CompressorParams{
			Sustain: percentOf(k, "sustain"), Level: percentOf(k, "level"),
		}
	case "gate":
		e.Spec.NoiseGate = true
		e.Spec.GateParams = device.GateParams{
			Threshold: percentOf(k, "threshold"), Decay: percentOf(k, "decay"),
		}
	case "mod":
		e.Spec.Mod = target
		e.Spec.ModParams = device.ModParams{
			Speed: percentOf(k, "speed"), Depth: percentOf(k, "depth"),
			PreDelay: percentOf(k, "predelay"), Feedback: percentOf(k, "feedback"),
			Mix: percentOf(k, "mix"),
		}
	case "echo":
		e.Spec.Echo = target
		e.Spec.EchoParams = device.EchoParams{
			Time: millisOf(k, "time"), Feedback: percentOf(k, "feedback"),
			Bass: percentOf(k, "bass"), Treble: percentOf(k, "treble"),
			Mix: percentOf(k, "mix"),
		}
	case "reverb":
		e.Spec.Reverb = target
		e.Spec.ReverbParams = device.ReverbParams{
			Level: percentOf(k, "level"), Decay: percentOf(k, "decay"),
			PreDelay: millisOf(k, "predelay"), Tone: percentOf(k, "tone"),
			Mix: percentOf(k, "mix"),
		}
	}
}

// familyOf names the THR block an effect belongs to.
func familyOf(d device.Device, name string) string {
	switch name {
	case "Compressor":
		return "comp"
	case "Noise Gate":
		return "gate"
	}
	for _, family := range []struct {
		key   string
		items []device.Item
	}{{"mod", d.Modulation}, {"echo", d.Echo}, {"reverb", d.Reverb}} {
		for _, item := range family.items {
			if item.Name == name {
				return family.key
			}
		}
	}
	return ""
}

func (e *Encoded) noteVerbatim(block xchange.Block, k map[string]knobValue) {
	for canonical := range k {
		e.Verbatim = append(e.Verbatim, block.Model+"."+canonical)
	}
}

// knobValue is one copied knob, keeping its unit so a rounded value can only
// land on a knob measured the same way.
type knobValue struct {
	value int
	unit  xchange.Unit
}

func knobs(block xchange.Block, carried []string) map[string]knobValue {
	out := make(map[string]knobValue, len(carried))
	for _, canonical := range carried {
		for _, p := range block.Params {
			if p.Canonical != canonical {
				continue
			}
			if p.Unit != xchange.UnitPercent && p.Unit != xchange.UnitMillisecond {
				break
			}
			out[canonical] = knobValue{value: int(math.Round(p.Value)), unit: p.Unit}
			break
		}
	}
	return out
}

func percentOf(k map[string]knobValue, canonical string) int {
	if v, ok := k[canonical]; ok && v.unit == xchange.UnitPercent {
		return v.value
	}
	return device.Unset
}

func millisOf(k map[string]knobValue, canonical string) int {
	if v, ok := k[canonical]; ok && v.unit == xchange.UnitMillisecond {
		return v.value
	}
	return device.Unset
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
