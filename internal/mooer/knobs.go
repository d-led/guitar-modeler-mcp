package mooer

// moduleKnobLabels lists each module's knobs as a player reads them, in the
// order the module stores them. It is the one list behind both what a reader
// reports and which knobs a cross-device plan may carry, so a knob is never
// named one way when decoding and another when encoding.
var moduleKnobLabels = map[string][]string{
	"fx":     {"Q", "Position", "Peak", "Level", "Param5", "Param6"},
	"od":     {"Volume", "Tone", "Gain"},
	"amp":    {"Gain", "Bass", "Mid", "Treble", "Presence", "Master"},
	"cab":    {"Mic", "Center", "Distance", "Tube"},
	"ns":     {"Attack", "Release", "Threshold"},
	"eq":     {"Band 1", "Band 2", "Band 3", "Band 4", "Band 5", "Band 6", "Band 7", "Band 8", "Band 9", "Band 10", "Band 11", "Band 12"},
	"mod":    {"Rate", "Level", "Depth", "Param4", "Param5"},
	"delay":  {"Level", "Feedback", "Time", "Subdivision", "Time B", "Param5", "Param6"},
	"reverb": {"Pre Delay", "Level", "Decay", "Tone"},
}

// ModuleKnobs returns a module's knob labels, nil for a module without knobs.
func ModuleKnobs(module string) []string {
	return moduleKnobLabels[module]
}
