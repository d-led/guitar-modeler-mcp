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
// order the module stores them. Every delay but DYNAMIC shows level, feedback, time
// and the note division; DYNAMIC adds its threshold as the sixth slot, and the
// two-head delay has a division for each head. An empty name means the model has no
// knob in that slot - the two-head delay never shows a threshold, and the other
// models never show a second time - so a reader reports the knobs the device shows
// instead of the bytes the record happens to hold.
//
// Provenance: the names are the device's own. The GE150 Edit app's preset.json
// carries one knob list per delay type, and the GE100 Pro editor's catalogue states
// the same names for its models; the GE200's firmware labels the delay models by
// family (plain 1 to 7, DYNAMIC with THRES on model 8, TWO-HEAD with SUB A and SUB B
// on model 9), as documented by the free ge200-editor project (MIT,
// `ge200/params.py`). Only facts were taken, none of that project's code.
var delayKnobLabels = keyedModLabels(map[string][]string{
	"DIGITAL":  {"Level", "Feedback", "Time", "Sub-D"},
	"ANALOG":   {"Level", "Feedback", "Time", "Sub-D"},
	"REAL":     {"Level", "Feedback", "Time", "Sub-D"},
	"TAPE":     {"Level", "Feedback", "Time", "Sub-D"},
	"MOD":      {"Level", "Feedback", "Time", "Sub-D"},
	"REVERSE":  {"Level", "Feedback", "Time", "Sub-D"},
	"PINGPONG": {"Level", "Feedback", "Time", "Sub-D"},
	"DYNAMIC":  {"Level", "Feedback", "Time", "Sub-D", "", "Thres", ""},
})

// withDualDelay adds the two-head delay, for the devices whose record holds both
// heads: the classic GE150 as JSON knobs and the GE200 as the second time in the wide
// field at 0x360. The GE150 Pro keeps one time inside its record and says nothing
// about a second head, so it does not get this row.
func withDualDelay(table map[string][]string) map[string][]string {
	out := make(map[string][]string, len(table)+1)
	for model, names := range table {
		out[model] = names
	}
	out[modKey("DUAL DELAY")] = []string{"Level", "Feedback", "Time A", "Sub A", "Time B", "", "Sub B"}
	return out
}

// fxKnobLabels names the fx module's slots as each model of the GE200 family uses them,
// all four of which are real knobs: a wah is a Q, a position, a peak and a level, an
// auto wah is a rate and a range, and the compressors are an attack, a threshold, a
// ratio and a level. The shared names called every one of them Q and Position.
//
// Provenance: the firmware's own label table for the fx models, as documented by the
// free ge200-editor project (MIT, `ge200/params.py`, models 1 to 8); facts only.
var fxKnobLabels = keyedModLabels(map[string][]string{
	"CRY WAH":     {"Q", "Position", "Peak", "Level"},
	"535 WAH":     {"Q", "Position", "Peak", "Level"},
	"AUTO WAH":    {"Rate", "Range", "Peak", "Level"},
	"TALK WAH AH": {"Rate", "Range", "Peak", "Level"},
	"TALK WAH OH": {"Rate", "Range", "Peak", "Level"},
	"TOUCH WAH":   {"Attack", "Sens", "Peak", "Level"},
	"YELLOW COMP": {"Attack", "Thres", "Ratio", "Level"},
	"BLUE COMP":   {"Attack", "Thres", "Ratio", "Level"},
})

// deviceModKnobs is the modulation table of a device that names its models' knobs
// itself; every other device keeps the shared one.
var deviceModKnobs = map[string]map[string][]string{
	"ge100pro": ge100ProModLabels(),
}

// deviceFXKnobs is the table of a device that names the fx module by model. The GE100
// Pro's catalogue calls a compressor's sliders Sens and Level where the shared table
// counts Q and Position.
var deviceFXKnobs = map[string]map[string][]string{
	"ge100pro": ge100ProFXLabels(),
}

// ge100ProFXLabels is the GE100 Pro's fx table from its own generated catalogue. A
// model's list is what the device shows, so it stays whole even where it is longer than
// the four sliders the shared preset can carry; the knob table is the one that caps.
func ge100ProFXLabels() map[string][]string {
	out := make(map[string][]string, len(ge100ProEffects["fx"]))
	for _, model := range ge100ProEffects["fx"] {
		out[modKey(model.Name)] = model.Params
	}
	return out
}

// deviceDelayKnobs is the delay table of a device that names its delay models the
// way the device does; a device that is not here keeps the shared names.
var deviceDelayKnobs = map[string]map[string][]string{
	"ge150":    withDualDelay(delayKnobLabels),
	"ge200":    withDualDelay(delayKnobLabels),
	"ge100pro": ge100ProDelayLabels(),
}

// ge100ProModLabels is the GE100 Pro's modulation table, taken from its own generated
// catalogue: its editor names each model's knobs, and a knob's place in that list is its
// wire order. The names are the device's own, so a tremolo's second slider is its
// Intensity rather than the shared table's Level.
func ge100ProModLabels() map[string][]string {
	out := make(map[string][]string, len(ge100ProEffects["mod"]))
	for _, model := range ge100ProEffects["mod"] {
		out[modKey(model.Name)] = model.Params
	}
	return out
}

// ge100ProDelayLabels is the GE100 Pro's delay table, taken from its own generated
// catalogue: the editor names every model's knobs, and a knob's place in that list is
// its wire order, so the table the catalogue prints is the table a reader needs. That
// is what names the dynamic delay's threshold and the dual delay's second time and
// division, which the shared names cannot.
func ge100ProDelayLabels() map[string][]string {
	out := make(map[string][]string, len(ge100ProEffects["delay"]))
	for _, model := range ge100ProEffects["delay"] {
		out[modKey(model.Name)] = model.Params
	}
	return out
}

// keyedModLabels indexes a table the way a lookup asks for it.
func keyedModLabels(byName map[string][]string) map[string][]string {
	out := make(map[string][]string, len(byName))
	for name, labels := range byName {
		out[modKey(name)] = labels
	}
	return out
}

// knobLabelsFor is the table a device names a module by, nil for a module no device
// names per model.
func knobLabelsFor(device, module string) map[string][]string {
	switch module {
	case "fx":
		if table, ok := deviceFXKnobs[device]; ok {
			return table
		}
		return fxKnobLabels
	case "mod":
		if table, ok := deviceModKnobs[device]; ok {
			return table
		}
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

// KeepsSecondDelayTime reports whether a device's record has a slot for the two-head
// delay's second time: the GE200 keeps it in the wide field at 0x360 and the classic
// GE150 as a JSON knob, while the GE150 Pro's record keeps one time and says nothing
// about a second head. A device that cannot keep it must not claim it can, or a plan
// would say a value travelled and the write would drop it.
func KeepsSecondDelayTime(device string) bool {
	switch device {
	case "ge200", "ge150", "ge100pro":
		return true
	default:
		return false
	}
}

// secondTimeSlot is the delay record's fifth slot, the two-head delay's second time.
// A device whose record has no such slot names the slots after it one place earlier.
const secondTimeSlot = 4

// withoutSecondTime drops the second time's slot from a delay row.
func withoutSecondTime(slots []string) []string {
	if len(slots) <= secondTimeSlot {
		return slots
	}
	out := make([]string, 0, len(slots)-1)
	out = append(out, slots[:secondTimeSlot]...)
	return append(out, slots[secondTimeSlot+1:]...)
}

// ModuleKnobSlots returns one name per slot of a module's record, "" where the model
// has no knob there - what a decoder needs, because it reads the slots in order.
func ModuleKnobSlots(device, module, model string) []string {
	slots := moduleKnobLabels[module]
	if table := knobLabelsFor(device, module); table != nil {
		if names, ok := table[modKey(model)]; ok {
			slots = names
		}
	}
	if module == "delay" && !KeepsSecondDelayTime(device) {
		return withoutSecondTime(slots)
	}
	return slots
}

// ModuleKnobsFor returns the knobs a model really shows: the slots it has, in the
// device's own names, with the slots the model leaves empty dropped. A catalogue or
// a recipe asks for this, never for the record's layout.
func ModuleKnobsFor(device, module, model string) []string {
	slots := ModuleKnobSlots(device, module, model)
	out := make([]string, 0, len(slots))
	for _, name := range slots {
		if strings.TrimSpace(name) != "" {
			out = append(out, name)
		}
	}
	return out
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
