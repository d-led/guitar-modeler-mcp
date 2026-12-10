package thr

import (
	device "github.com/d-led/guitar-modeler-mcp/internal/thr"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// familyKnobs is what each of the THR's blocks has a knob for, with the unit the
// unit reads the knob in. It is the table fillFamily fills, kept beside it so a
// knob added to one is added to the other.
//
// The model only chooses which of its family's programs plays, and Yamaha
// publishes no list of the knobs each effect uses, so this answers for the family:
// a modulation model carries a rate, an echo model carries a time in
// milliseconds, a reverb carries none.
var familyKnobs = map[string]map[string]xchange.Unit{
	"comp": {
		"sustain": xchange.UnitPercent,
		"level":   xchange.UnitPercent,
	},
	"gate": {
		"threshold": xchange.UnitPercent,
		"decay":     xchange.UnitPercent,
	},
	"mod": {
		"speed":    xchange.UnitPercent,
		"depth":    xchange.UnitPercent,
		"predelay": xchange.UnitPercent,
		"feedback": xchange.UnitPercent,
		"mix":      xchange.UnitPercent,
	},
	"echo": {
		"time":     xchange.UnitMillisecond,
		"feedback": xchange.UnitPercent,
		"bass":     xchange.UnitPercent,
		"treble":   xchange.UnitPercent,
		"mix":      xchange.UnitPercent,
	},
	"reverb": {
		"level":    xchange.UnitPercent,
		"decay":    xchange.UnitPercent,
		"predelay": xchange.UnitMillisecond,
		"tone":     xchange.UnitPercent,
		"mix":      xchange.UnitPercent,
	},
}

// Carries reports whether a THR model's own knobs take a value as it stands - the
// same test the writer applies. A chooser asks before it picks a model, so a
// measured time lands on an echo rather than on a modulation program that has no
// time knob at all.
func Carries(model string, param xchange.Param) bool {
	family := familyOf(device.Default(), model)
	unit, ok := familyKnobs[family][param.Canonical]
	return ok && xchange.Takes(unit, param)
}
