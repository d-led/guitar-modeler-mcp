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

// familyKnobs is the fallback for a model the device table does not list. It is
// the table fillFamily fills, kept beside it so a knob added to one is added to
// the other. A model the device table does know answers from modelKnobs, which
// is where the THR Remote knob sets live: the model, not the family, decides.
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

// knobFor is the knob a model's block has for a canonical name. The device
// table answers for every effect model it lists; the family table answers for
// the blocks that have one model of their kind (compressor, gate).
func knobFor(model, canonical string) (knobSpec, bool) {
	if ks, ok := device.ModelKnobs(model); ok {
		for _, k := range ks {
			if k.Canonical != canonical {
				continue
			}
			unit := xchange.UnitPercent
			if k.Millis {
				unit = xchange.UnitMillisecond
			}
			return knobSpec{label: k.Label, unit: unit}, true
		}
		return knobSpec{}, false
	}
	k, ok := familyKnobs[familyOf(device.Default(), model)][canonical]
	return k, ok
}
