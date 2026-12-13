package mooer

import "strings"

// modKnobLabels names the MOD module's slots as each model uses them, in the wire
// order the module stores them. A model uses as many slots as it has knobs; the
// slots it does not use keep the generic names, so a reader never gives a name to
// a byte nobody named.
//
// The families are the device's own: the three phasers share one list, the two
// flangers another, and the chorus even puts its depth in the fourth slot. What
// this buys is that a value lands where the model keeps it - a flanger's feedback
// is its third slot, not a "depth" - and that a reader shows RATE / MIX / FEEDBACK
// rather than Rate / Level / Depth.
//
// Provenance: these are the knob names the GE200 shows for each model, as recorded
// in the label tables of its firmware by the free ge200-editor project (MIT). Only
// facts were taken, none of its code. Our catalogues list the same nineteen
// modulation models in the same order on every Mooer model this tool writes, so one
// table serves them all; a model whose name is not here keeps the shared names.
var modKnobLabels = keyedModLabels(map[string][]string{
	"PHASER":      {"Rate", "Level", "Depth"},
	"STEP PHASER": {"Rate", "Level", "Depth"},
	"FAT PHASER":  {"Rate", "Level", "Depth"},
	"FLANGER":     {"Rate", "Mix", "Feedback"},
	"JET FLANGER": {"Rate", "Mix", "Feedback"},
	"TREMOLO":     {"Rate", "Mix", "Tone"},
	"STUTTER":     {"Rate", "Mix", "Tone"},
	"VIBRATO":     {"Rate", "Depth", "Tone"},
	"PITCH SHIFT": {"Pitch", "Mix", "Tone"},
	"DETUNE":      {"Pitch", "Mix", "Tone"},
	"ROTARY":      {"Rate", "Mix", "Tone"},
	"ANA-CHORUS":  {"Rate", "Mix", "Tone", "Depth"},
	"TRI-CHORUS":  {"Rate", "Mix", "Tone", "Depth"},
	"RING MOD":    {"Rate", "Mix", "Tone"},
	"Q-FILTER":    {"Rate", "Mix", "Q"},
	"HIGH PASS":   {"Rate", "Mix", "Range"},
	"LOW PASS":    {"Rate", "Mix", "Range"},
	"SLOW GEAR":   {"Rise", "Level"},
	"LOFI":        {"Sample", "Mix", "Bit"},
	"MONO PITCH":  {"Pitch", "Mix", "Tone"},
})

// delayKnobLabels names the delay module's slots as each model uses them, in the
// order the model has them. Every delay but DYNAMIC shows level, feedback, time and
// the note division; DYNAMIC adds its threshold. Naming these is what keeps the
// fourth slot from being read as a fifth knob the device never shows.
//
// The DUAL DELAY is absent above because its slots are the ones the records fill in
// differently; see dualDelayLabels.
//
// Provenance: the names are the device's own. The GE150 Edit app's preset.json
// carries one knob list per delay type, and the GE100 Pro editor's catalogue states
// the same names for its models; the GE200's firmware labels the delay models by
// family (plain 1 to 7, DYNAMIC with THRES on model 8, TWO-HEAD with SUB A on model
// 9), as documented by the free ge200-editor project (MIT, `ge200/params.py`). Only
// facts were taken, none of that project's code.
var delayKnobLabels = keyedModLabels(map[string][]string{
	"DIGITAL":  {"Level", "Feedback", "Time", "Sub-D"},
	"ANALOG":   {"Level", "Feedback", "Time", "Sub-D"},
	"REAL":     {"Level", "Feedback", "Time", "Sub-D"},
	"TAPE":     {"Level", "Feedback", "Time", "Sub-D"},
	"MOD":      {"Level", "Feedback", "Time", "Sub-D"},
	"REVERSE":  {"Level", "Feedback", "Time", "Sub-D"},
	"PINGPONG": {"Level", "Feedback", "Time", "Sub-D"},
	"DYNAMIC":  {"Level", "Feedback", "Time", "Sub-D", "Thres"},
})

// dualDelayLabels is the two-head delay as the devices that hold both heads name it:
// the classic GE150 keeps them as JSON knobs, and its own app's preset.json says so.
// The .mo record keeps one time and one byte for the second division, so a device
// that writes it keeps the shared names until the record carries the second time.
var dualDelayLabels = []string{"Level", "Feedback", "Time A", "Sub A", "Time B", "Sub B"}

// keyedModLabels indexes a table the way a lookup asks for it.
func keyedModLabels(byName map[string][]string) map[string][]string {
	out := make(map[string][]string, len(byName))
	for name, labels := range byName {
		out[modKey(name)] = labels
	}
	return out
}

// withDualDelay adds the two-head delay to a delay table.
func withDualDelay(table map[string][]string) map[string][]string {
	out := make(map[string][]string, len(table)+1)
	for model, names := range table {
		out[model] = names
	}
	out[modKey("DUAL DELAY")] = dualDelayLabels
	return out
}

// deviceDelayKnobs is the delay table of a device that names the two-head delay.
var deviceDelayKnobs = map[string]map[string][]string{
	"ge150": withDualDelay(delayKnobLabels),
}

// knobLabelsFor is the table a device names a module by, nil for a module no device
// names per model.
func knobLabelsFor(device, module string) map[string][]string {
	switch module {
	case "mod":
		return modKnobLabels
	case "delay":
		if table, ok := deviceDelayKnobs[device]; ok {
			return table
		}
		return delayKnobLabels
	default:
		return nil
	}
}

// ModuleKnobsFor returns a module's knob labels for one model on one device: the
// shared list, with the model's own names where the device gives them. A model that
// uses fewer slots than the record holds gets only the knobs it has - a flanger
// shows three, and the fourth and fifth bytes keep a default the player never set. A
// module this device labels per model nowhere keeps the shared list, and an unknown
// model keeps it too, so a caller never reads a name the device does not use.
func ModuleKnobsFor(device, module, model string) []string {
	if table := knobLabelsFor(device, module); table != nil {
		if names, ok := table[modKey(model)]; ok {
			return names
		}
	}
	return moduleKnobLabels[module]
}

// modKey is how a model name is looked up: upper case, anything that is not a
// letter or a digit dropped, so "ANA CHORUS", "Ana-Chorus" and "ana chorus" are
// the same model.
func modKey(name string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(name)) {
		if r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
