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
	Spec device.Spec
	Lost []string // blocks with no target model, or no free block on the device
	// sharedLists says the source and the target count the same catalogues, so a
	// selector index means the same entry on both.
	sharedLists bool
	Verbatim    []string // "block.knob" values copied because both sides use the unit
}

// Encode builds a THR spec from a neutral preset and the plan made for it. The
// device has one block per family, so a second amp, modulation, echo, reverb,
// compressor or gate is reported instead of overwriting the first.
func Encode(p xchange.Preset, report plan.Report) (Encoded, error) {
	if report.Target != Device {
		return Encoded{}, fmt.Errorf("the plan targets %q, this encoder writes %q", report.Target, Device)
	}
	blocks := plan.BlocksByModel(p)
	e := Encoded{Spec: device.NewSpec(), sharedLists: report.SharedLists}
	e.Spec.Name = p.Name
	// The preset's tempo is the one a rate-synced effect is played against, so a
	// tempo the draft carries does not have to be typed in twice.
	e.Spec.Tempo = int(math.Round(p.TempoBPM))
	taken := map[string]bool{}

	e.Lost = append(e.Lost, plan.Apply(report, blocks, func(entry plan.Entry, block xchange.Block) error {
		return e.place(entry, block, taken)
	})...)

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
	k, lost := xchange.CarryForWith(block, entry.Carried, e.sharedLists, e.whyLeft(entry.Target))
	e.Lost = append(e.Lost, lost...)
	r := &reader{knobs: k}
	e.Spec.Amp = entry.Target
	e.Spec.AmpParams = device.AmpParams{
		Gain:   r.percent("gain"),
		Master: device.Unset,
		Bass:   r.percent("bass"),
		Mid:    r.percent("mid"),
		Treble: r.percent("treble"),
	}
	if master, ok := r.ampOutput(); ok {
		e.Spec.AmpParams.Master = master
	}
	e.noteUnplaced(block, entry.Target, r)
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
	k, lost := xchange.CarryForWith(block, entry.Carried, e.sharedLists, e.whyLeft(entry.Target))
	e.Lost = append(e.Lost, lost...)
	r := &reader{knobs: k}
	e.fillFamily(family, entry.Target, r)
	e.noteUnplaced(block, entry.Target, r)
	e.noteVerbatim(block, k)
	return nil
}

func (e *Encoded) fillFamily(family, target string, r *reader) {
	switch family {
	case "comp":
		e.Spec.Compressor = true
		e.Spec.CompParams = device.CompressorParams{
			Sustain: r.percent("sustain"), Level: r.percent("level"),
		}
	case "gate":
		e.Spec.NoiseGate = true
		e.Spec.GateParams = device.GateParams{
			Threshold: r.percent("threshold"), Decay: r.percent("decay"),
		}
	case "mod":
		e.Spec.Mod = target
		e.Spec.ModParams = device.ModParams{
			Speed: r.percent("speed"), Depth: r.percent("depth"),
			PreDelay: r.percent("predelay"), Feedback: r.percent("feedback"),
			Mix: r.percent("mix"),
		}
	case "echo":
		e.Spec.Echo = target
		e.Spec.EchoParams = device.EchoParams{
			Time: r.millis("time"), Feedback: r.percent("feedback"),
			Bass: r.percent("bass"), Treble: r.percent("treble"),
			Mix: r.percent("mix"),
		}
	case "reverb":
		e.Spec.Reverb = target
		e.Spec.ReverbParams = device.ReverbParams{
			Decay: r.percent("decay"), PreDelay: r.millis("predelay"),
			Tone: r.percent("tone"), Mix: r.percent("mix"),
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

// noteUnplaced names every carried value the THR had no knob for, and says how
// its knob measures the value when it has one but reads it differently.
// whyLeft answers, for a value the THR block cannot take, whether the block has
// a knob that measures the same thing in another unit. The answer names that
// knob, which is why it is looked up on the target model.
func (e *Encoded) whyLeft(target string) func(canonical string, value xchange.Knob) (string, bool) {
	return func(canonical string, value xchange.Knob) (string, bool) {
		return whyNot(target, canonical, value)
	}
}

// noteUnplaced names the values the THR block has no knob for. The knob that
// measures the same thing in another unit is looked up on the TARGET block: the
// source's model name is not in the THR's own table, so asking with it answered
// "no knob there takes it" about a knob the block does have.
func (e *Encoded) noteUnplaced(block xchange.Block, target string, r *reader) {
	e.Lost = append(e.Lost, xchange.UnplacedValuesBecause(block.Model, r.knobs, r.used,
		func(canonical string, value xchange.Knob) (string, bool) {
			return whyNot(target, canonical, value)
		})...)
}

func (e *Encoded) noteVerbatim(block xchange.Block, k xchange.Knobs) {
	e.Verbatim = append(e.Verbatim, k.Names(block)...)
}

// reader reads a block's carried values and remembers which ones it used, so
// the values the THR has no knob for can be named afterwards instead of dropped
// in silence.
type reader struct {
	knobs xchange.Knobs
	used  []string
}

func (r *reader) percent(canonical string) int {
	if v, ok := r.knobs.Rounded(canonical, xchange.UnitPercent); ok {
		r.placed(canonical)
		return v
	}
	return device.Unset
}

func (r *reader) millis(canonical string) int {
	if v, ok := r.knobs.Rounded(canonical, xchange.UnitMillisecond); ok {
		r.placed(canonical)
		return v
	}
	return device.Unset
}

// ampOutput reads the amp's output level, which the THR calls Master.
func (r *reader) ampOutput() (int, bool) {
	if v, ok := r.knobs.AmpOutput(); ok {
		r.placed("master", "level")
		return v, true
	}
	return 0, false
}

// placed remembers a value that reached a knob. A value in the wrong unit is
// not placed, so it is named in the report instead of passing for one that was.
func (r *reader) placed(canonicals ...string) { r.used = append(r.used, canonicals...) }
