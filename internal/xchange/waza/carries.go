package waza

import (
	device "github.com/d-led/guitar-modeler-mcp/internal/waza"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// familyKnobs is what each of the Air's blocks has a knob for, with the unit the
// unit reads the knob in. It is the table fillFamily fills, kept beside it so a
// knob added to one is added to the other.
//
// The MOD and FX blocks store every carried value under its own name, so a model
// in either of them carries whatever the writer can hand over at all. The delay
// measures its time in milliseconds and the reverb its tail in seconds, which is
// what tells a measured repeat from a measured decay.
var familyKnobs = map[string]map[string]xchange.Unit{
	"booster": {
		"gain":       xchange.UnitPercent,
		"bottom":     xchange.UnitPercent,
		"tone":       xchange.UnitPercent,
		"solo level": xchange.UnitPercent,
		"level":      xchange.UnitPercent,
		"mix":        xchange.UnitPercent,
	},
	"delay": {
		"time":     xchange.UnitMillisecond,
		"feedback": xchange.UnitPercent,
		"level":    xchange.UnitPercent,
		"mix":      xchange.UnitPercent,
	},
	"reverb": {
		"time":     xchange.UnitSecond,
		"predelay": xchange.UnitPercent,
		"level":    xchange.UnitPercent,
		"mix":      xchange.UnitPercent,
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
	unit, ok := familyKnobs[family][param.Canonical]
	return ok && xchange.Takes(unit, param)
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
