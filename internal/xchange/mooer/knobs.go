package mooer

import (
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	device "github.com/d-led/guitar-modeler-mcp/internal/mooer"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// field binds one knob of a Mooer module to the preset field it is stored in, so
// the decoder and the encoder read one table instead of two.
type field struct {
	// label is the knob's name on the device, e.g. "Pre Delay".
	label string
	// key is the name the device package's parameter applier expects.
	key  string
	unit xchange.Unit
	load func(device.Preset) float64
}

// amount is a 0-100 knob, the device's own scale for every amount.
func amount(label, key string, load func(device.Preset) float64) field {
	return field{label: label, key: key, unit: xchange.UnitPercent, load: load}
}

// option is a selector: its stored number is an index into the device's list.
func option(label, key string, load func(device.Preset) float64) field {
	return field{label: label, key: key, unit: xchange.UnitIndex, load: load}
}

// millis is a knob stored as a whole number of milliseconds.
func millis(label, key string, load func(device.Preset) float64) field {
	return field{label: label, key: key, unit: xchange.UnitMillisecond, load: load}
}

// canonicalOf is the shared knob name a field carries, so a carried list, which
// holds canonical names, finds it.
func canonicalOf(f field) string { return cookbook.Canonical(f.label) }

// knobFields is the module's knobs as this device stores them, for the model its
// preset selects: the shared preset's own fields, or the device's list where its
// layout differs. Both name a knob by the same key - the one the device package's
// applier expects - so the shared table supplies the label, the unit and where the
// value is stored, and the device's list decides which of them it has. The model's
// own names then go on top, because the same slot is a level on one model and the
// mix on the next, and the name is what a plan is matched against.
func knobFields(model device.Model, module string, effect uint8) []field {
	shared := moduleKnobs[module]
	if module == "delay" && !device.KeepsSecondDelayTime(model.Name) {
		shared = withoutSecondTime(shared)
	}
	if model.Knobs == nil {
		return named(shared, device.ModuleKnobSlots(model.Name, module, model.EffectName(module, effect)))
	}
	names := model.Knobs(module, effect)
	out := make([]field, 0, len(names))
	for _, name := range names {
		for _, f := range shared {
			if f.key == name {
				out = append(out, f)
				break
			}
		}
	}
	return named(out, device.ModuleKnobSlots(model.Name, module, model.EffectName(module, effect)))
}

// withoutSecondTime drops the two-head delay's second time from a module's fields: a
// device whose record keeps one time has nowhere to put it.
func withoutSecondTime(fields []field) []field {
	out := make([]field, 0, len(fields))
	for _, f := range fields {
		if f.key != "time_b_ms" {
			out = append(out, f)
		}
	}
	return out
}

// named gives each field the name the device's own table uses for its slot, so a
// flanger's third slot is its Feedback rather than a Depth, and drops the slots the
// model does not have - a flanger shows three knobs and its record's last two bytes
// keep a default nobody set. A slot the table names with an empty string is one the
// model has no knob for, so it goes too; a slot the table does not reach keeps the
// shared name. The fields are copied either way: the shared list is not a scratch pad.
func named(fields []field, labels []string) []field {
	out := make([]field, 0, len(fields))
	for i, f := range fields {
		if i >= len(labels) {
			break
		}
		name := strings.TrimSpace(labels[i])
		if name == "" {
			continue
		}
		f.label = name
		out = append(out, f)
	}
	return out
}

// Carries reports whether a module's knobs take a value as it stands, which is
// the test the writer applies. A chooser asks it before it picks a model, so a
// measured time lands on a model that plays it.
func Carries(model device.Model, target string, param xchange.Param) bool {
	module, ok := moduleFor(model, target)
	if !ok {
		return false
	}
	effect, _ := model.EffectIndex(module, target)
	for _, f := range knobFields(model, module, effect) {
		if canonicalOf(f) == param.Canonical && xchange.Takes(f.unit, param) {
			return true
		}
	}
	return false
}

// moduleKnobs lists each module's knobs in the order the device shows them.
var moduleKnobs = map[string][]field{
	"fx": {
		amount("Q", "q", func(p device.Preset) float64 { return float64(p.FX.Q) }),
		amount("Position", "position", func(p device.Preset) float64 { return float64(p.FX.Position) }),
		amount("Peak", "peak", func(p device.Preset) float64 { return float64(p.FX.Peak) }),
		amount("Level", "level", func(p device.Preset) float64 { return float64(p.FX.Level) }),
		amount("Param5", "param5", func(p device.Preset) float64 { return float64(p.FX.Param5) }),
		amount("Param6", "param6", func(p device.Preset) float64 { return float64(p.FX.Param6) }),
	},
	"od": {
		amount("Volume", "volume", func(p device.Preset) float64 { return float64(p.Drive.Volume) }),
		amount("Tone", "tone", func(p device.Preset) float64 { return float64(p.Drive.Tone) }),
		amount("Gain", "gain", func(p device.Preset) float64 { return float64(p.Drive.Gain) }),
	},
	"amp": {
		amount("Gain", "gain", func(p device.Preset) float64 { return float64(p.Amp.Gain) }),
		amount("Bass", "bass", func(p device.Preset) float64 { return float64(p.Amp.Bass) }),
		amount("Mid", "mid", func(p device.Preset) float64 { return float64(p.Amp.Mid) }),
		amount("Treble", "treble", func(p device.Preset) float64 { return float64(p.Amp.Treble) }),
		amount("Presence", "presence", func(p device.Preset) float64 { return float64(p.Amp.Presence) }),
		amount("Master", "master", func(p device.Preset) float64 { return float64(p.Amp.Master) }),
	},
	"cab": {
		option("Mic", "mic", func(p device.Preset) float64 { return float64(p.Cab.Mic) }),
		amount("Center", "center", func(p device.Preset) float64 { return float64(p.Cab.Center) }),
		amount("Distance", "distance", func(p device.Preset) float64 { return float64(p.Cab.Distance) }),
		option("Tube", "tube", func(p device.Preset) float64 { return float64(p.Cab.Tube) }),
	},
	"ns": {
		amount("Attack", "attack", func(p device.Preset) float64 { return float64(p.NoiseGate.Attack) }),
		amount("Release", "release", func(p device.Preset) float64 { return float64(p.NoiseGate.Release) }),
		amount("Threshold", "threshold", func(p device.Preset) float64 { return float64(p.NoiseGate.Threshold) }),
	},
	"eq": {
		amount("Band 1", "band1", func(p device.Preset) float64 { return float64(p.EQ.Bands[0]) }),
		amount("Band 2", "band2", func(p device.Preset) float64 { return float64(p.EQ.Bands[1]) }),
		amount("Band 3", "band3", func(p device.Preset) float64 { return float64(p.EQ.Bands[2]) }),
		amount("Band 4", "band4", func(p device.Preset) float64 { return float64(p.EQ.Bands[3]) }),
		amount("Band 5", "band5", func(p device.Preset) float64 { return float64(p.EQ.Bands[4]) }),
		amount("Band 6", "band6", func(p device.Preset) float64 { return float64(p.EQ.Bands[5]) }),
		amount("Band 7", "band7", func(p device.Preset) float64 { return float64(p.EQ.BandsExtra[0]) }),
		amount("Band 8", "band8", func(p device.Preset) float64 { return float64(p.EQ.BandsExtra[1]) }),
		amount("Band 9", "band9", func(p device.Preset) float64 { return float64(p.EQ.BandsExtra[2]) }),
		amount("Band 10", "band10", func(p device.Preset) float64 { return float64(p.EQ.BandsExtra[3]) }),
		amount("Band 11", "band11", func(p device.Preset) float64 { return float64(p.EQ.BandsExtra[4]) }),
		amount("Band 12", "band12", func(p device.Preset) float64 { return float64(p.EQ.BandsExtra[5]) }),
	},
	"mod": {
		amount("Rate", "rate", func(p device.Preset) float64 { return float64(p.Mod.Rate) }),
		amount("Level", "level", func(p device.Preset) float64 { return float64(p.Mod.Level) }),
		amount("Depth", "depth", func(p device.Preset) float64 { return float64(p.Mod.Depth) }),
		amount("Param4", "param4", func(p device.Preset) float64 { return float64(p.Mod.Param4) }),
		amount("Param5", "param5", func(p device.Preset) float64 { return float64(p.Mod.Param5) }),
	},
	"delay": {
		amount("Level", "level", func(p device.Preset) float64 { return float64(p.Delay.Level) }),
		amount("Feedback", "feedback", func(p device.Preset) float64 { return float64(p.Delay.Feedback) }),
		millis("Time", "time_ms", func(p device.Preset) float64 { return float64(p.Delay.TimeMS) }),
		option("Subdivision", "subdivision", func(p device.Preset) float64 { return float64(p.Delay.Subdivision) }),
		millis("Time B", "time_b_ms", func(p device.Preset) float64 { return float64(p.Delay.TimeBMS) }),
		amount("Param5", "param5", func(p device.Preset) float64 { return float64(p.Delay.Param5) }),
		amount("Param6", "param6", func(p device.Preset) float64 { return float64(p.Delay.Param6) }),
	},
	"reverb": {
		amount("Pre Delay", "pre_delay", func(p device.Preset) float64 { return float64(p.Reverb.PreDelay) }),
		amount("Level", "level", func(p device.Preset) float64 { return float64(p.Reverb.Level) }),
		amount("Decay", "decay", func(p device.Preset) float64 { return float64(p.Reverb.Decay) }),
		amount("Tone", "tone", func(p device.Preset) float64 { return float64(p.Reverb.Tone) }),
	},
}
