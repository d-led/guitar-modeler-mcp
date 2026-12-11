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

// keyedModLabels indexes the table the way a lookup asks for it.
func keyedModLabels(byName map[string][]string) map[string][]string {
	out := make(map[string][]string, len(byName))
	for name, labels := range byName {
		out[modKey(name)] = labels
	}
	return out
}

// ModuleKnobsFor returns a module's knob labels for one model: the shared list,
// with the model's own names where the device gives them. A model that uses fewer
// slots than the record holds gets only the knobs it has - a flanger shows three,
// and the fourth and fifth bytes keep a default the player never set. A module this
// device labels per model nowhere keeps the shared list, and an unknown model keeps
// it too, so a caller never reads a name the device does not use.
func ModuleKnobsFor(module, model string) []string {
	shared := moduleKnobLabels[module]
	if module != "mod" {
		return shared
	}
	if names, ok := modKnobLabels[modKey(model)]; ok {
		return names
	}
	return shared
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
