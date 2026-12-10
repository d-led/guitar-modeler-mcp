package waza

import (
	"sort"

	device "github.com/d-led/guitar-modeler-mcp/internal/waza"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// knobSpec is one of a block's knobs as the Air names it, with the unit it reads.
type knobSpec struct {
	label string
	unit  xchange.Unit
}

// familyKnobs is what each of the Air's blocks has a knob for. It is the table
// fillFamily fills, kept beside it so a knob added to one is added to the other.
//
// The MOD and FX blocks store every carried value under its own name, so a model
// in either of them carries whatever the writer can hand over at all. The delay
// measures its time in milliseconds and the reverb its tail in seconds, which is
// what tells a measured repeat from a measured decay.
var familyKnobs = map[string]map[string]knobSpec{
	"amp": {
		"gain":     {"Gain", xchange.UnitPercent},
		"bass":     {"Bass", xchange.UnitPercent},
		"mid":      {"Middle", xchange.UnitPercent},
		"treble":   {"Treble", xchange.UnitPercent},
		"presence": {"Presence", xchange.UnitPercent},
		// The amp's output is the one knob two canonical names reach, so both are
		// the Volume the writer sets rather than a value it left behind.
		"level":  {"Volume", xchange.UnitPercent},
		"master": {"Volume", xchange.UnitPercent},
	},
	"booster": {
		"gain":       {"Drive", xchange.UnitPercent},
		"bottom":     {"Bottom", xchange.UnitPercent},
		"tone":       {"Tone", xchange.UnitPercent},
		"solo level": {"Solo Level", xchange.UnitPercent},
		"level":      {"Level", xchange.UnitPercent},
		"mix":        {"Direct Mix", xchange.UnitPercent},
	},
	"delay": {
		"time":     {"Time", xchange.UnitMillisecond},
		"feedback": {"Feedback", xchange.UnitPercent},
		"level":    {"Level", xchange.UnitPercent},
		"mix":      {"Direct Mix", xchange.UnitPercent},
	},
	"reverb": {
		"time":     {"Time", xchange.UnitSecond},
		"predelay": {"Pre-Delay", xchange.UnitPercent},
		"level":    {"Level", xchange.UnitPercent},
		"mix":      {"Direct Mix", xchange.UnitPercent},
	},
}

// Carries reports whether a Waza Air model's own knobs take a value as it stands -
// the same test the writer applies. A chooser asks before it picks a model, so a
// measured tail lands on a reverb and a measured repeat on a delay.
func Carries(model string, param xchange.Param) bool {
	family := familyOf(device.Default(), model)
	if family == "mod" || family == "fx" {
		return takesWhateverItIs(param)
	}
	k, ok := knobFor(model, param.Canonical)
	return ok && xchange.Takes(k.unit, param)
}

// whyNot says why a model left a carried value behind: its knob measures the same
// thing in another unit. It answers nothing when the model has no such knob, so
// the report keeps its plain "no knob there takes it".
func whyNot(model, canonical string, value xchange.Knob) (string, bool) {
	k, ok := knobFor(model, canonical)
	if !ok || k.unit == value.Unit {
		return "", false
	}
	return xchange.WhyNotKnob(k.label, k.unit, value.Unit), true
}

// knobFor is the knob a model's block has for a canonical name.
func knobFor(model, canonical string) (knobSpec, bool) {
	k, ok := familyKnobs[familyOf(device.Default(), model)][canonical]
	return k, ok
}

// usedBy is the names of a block's carried values that its family has a knob for,
// which is what the writer places. The MOD and FX blocks store every value under
// its own name, so they place whatever they were handed.
func usedBy(family string, k xchange.Knobs) []string {
	used := make([]string, 0, len(k))
	for canonical := range k {
		if family == "mod" || family == "fx" {
			used = append(used, canonical)
			continue
		}
		if _, ok := familyKnobs[family][canonical]; ok {
			used = append(used, canonical)
		}
	}
	sort.Strings(used)
	return used
}

// takesWhateverItIs reports whether the writer hands the value over at all, which
// is what a block storing its values by name takes.
func takesWhateverItIs(param xchange.Param) bool {
	for _, unit := range []xchange.Unit{xchange.UnitPercent, xchange.UnitMillisecond, xchange.UnitSecond} {
		if xchange.Takes(unit, param) {
			return true
		}
	}
	return false
}
