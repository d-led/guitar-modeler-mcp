package thr

import (
	device "github.com/d-led/guitar-modeler-mcp/internal/thr"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// knobSpec is one of a block's knobs as the THR names it, with the unit it reads.
type knobSpec struct {
	label string
	unit  xchange.Unit
}

// familyKnobs is what each of the THR's blocks has a knob for. It is the table
// fillFamily fills, kept beside it so a knob added to one is added to the other.
//
// The model only chooses which of its family's programs plays, and Yamaha
// publishes no list of the knobs each effect uses, so this answers for the family:
// a modulation model carries a rate, an echo model carries a time in
// milliseconds, a reverb carries none.
var familyKnobs = map[string]map[string]knobSpec{
	"comp": {
		"sustain": {"Sustain", xchange.UnitPercent},
		"level":   {"Level", xchange.UnitPercent},
	},
	"gate": {
		"threshold": {"Threshold", xchange.UnitPercent},
		"decay":     {"Decay", xchange.UnitPercent},
	},
	"mod": {
		"speed":    {"Speed", xchange.UnitPercent},
		"depth":    {"Depth", xchange.UnitPercent},
		"predelay": {"Pre-Delay", xchange.UnitPercent},
		"feedback": {"Feedback", xchange.UnitPercent},
		"mix":      {"Mix", xchange.UnitPercent},
	},
	"echo": {
		"time":     {"Time", xchange.UnitMillisecond},
		"feedback": {"Feedback", xchange.UnitPercent},
		"bass":     {"Bass", xchange.UnitPercent},
		"treble":   {"Treble", xchange.UnitPercent},
		"mix":      {"Mix", xchange.UnitPercent},
	},
	"reverb": {
		"level":    {"Level", xchange.UnitPercent},
		"decay":    {"Decay", xchange.UnitPercent},
		"predelay": {"Pre-Delay", xchange.UnitMillisecond},
		"tone":     {"Tone", xchange.UnitPercent},
		"mix":      {"Mix", xchange.UnitPercent},
	},
}

// Carries reports whether a THR model's own knobs take a value as it stands - the
// same test the writer applies. A chooser asks before it picks a model, so a
// measured time lands on an echo rather than on a modulation program that has no
// time knob at all.
func Carries(model string, param xchange.Param) bool {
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
