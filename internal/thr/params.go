package thr

// Unset marks a knob whose value was not specified. The setup card omits
// unset knobs, so an agent never prints a value it did not actually choose.
const Unset = -1

// Noon is the neutral position of every 0-100 knob: the value the generator
// writes for a knob left unset, and the midpoint the caveats compare against.
const Noon = 50

// AmpParams are the THR-II amp controls, each on a 0-100 scale.
type AmpParams struct {
	Gain   int
	Master int
	Bass   int
	Mid    int
	Treble int
}

// ModParams are the EFFECT knob controls, each on a 0-100 scale. Not every
// modulation type uses every knob (chorus has no feedback, for example), so
// unused knobs stay Unset and are omitted from the card.
type ModParams struct {
	Speed    int
	Depth    int
	PreDelay int
	Feedback int
	Mix      int
}

// EchoParams are the ECHO knob controls. Time is in milliseconds; the rest are
// 0-100.
type EchoParams struct {
	Time     int
	Feedback int
	Bass     int
	Treble   int
	Mix      int
}

// ReverbParams are the REVERB knob controls. PreDelay is in milliseconds; the
// rest are 0-100. Decay is the length, which the spring model stores as Time.
// There is no Level: every THR reverb blends with Mix.
type ReverbParams struct {
	Decay    int
	PreDelay int
	Tone     int
	Mix      int
}

// CompressorParams are the app-only compressor controls, each 0-100.
type CompressorParams struct {
	Sustain int
	Level   int
}

// GateParams are the app-only noise gate controls, each 0-100.
type GateParams struct {
	Threshold int
	Decay     int
}

// Levels are the global guitar-input and audio-output levels, each 0-100.
type Levels struct {
	Guitar int
	Audio  int
}

// knob is one named control with its value, as displayed on the setup card.
type knob struct {
	name  string
	value int
}

// Knob is one control a THR effect model has: the neutral name the rest of the
// tool uses, the name THR Remote shows, and whether the value is milliseconds.
type Knob struct {
	Canonical string
	Label     string
	// Millis marks a knob stored in milliseconds - the echo's Time and the
	// hall, plate and room Pre-Delay. Every other knob is a 0-100 dial.
	Millis bool
}

// modelKnobs is the control table THR Remote itself ships (effect.models,
// echo.models and reverb.models in the app bundle). The model, not the family,
// decides which knobs exist: a flanger has no feedback control, and Spring has
// one length knob where Hall has Decay and Pre-Delay. No THR effect has a
// Level - the wet amount is Mix.
var modelKnobs = map[string][]Knob{
	"CHORUS": {
		{Canonical: "speed", Label: "Speed"},
		{Canonical: "depth", Label: "Depth"},
		{Canonical: "predelay", Label: "Pre-Delay"},
		{Canonical: "feedback", Label: "Feedback"},
		{Canonical: "mix", Label: "Mix"},
	},
	"FLANGER": {
		{Canonical: "speed", Label: "Speed"},
		{Canonical: "depth", Label: "Depth"},
		{Canonical: "mix", Label: "Mix"},
	},
	"PHASER": {
		{Canonical: "speed", Label: "Speed"},
		{Canonical: "feedback", Label: "Feedback"},
		{Canonical: "mix", Label: "Mix"},
	},
	"TREMOLO": {
		{Canonical: "speed", Label: "Speed"},
		{Canonical: "depth", Label: "Depth"},
		{Canonical: "mix", Label: "Mix"},
	},
	"Tape": {
		{Canonical: "time", Label: "Time", Millis: true},
		{Canonical: "feedback", Label: "Feedback"},
		{Canonical: "bass", Label: "Bass"},
		{Canonical: "treble", Label: "Treble"},
		{Canonical: "mix", Label: "Mix"},
	},
	"Digital Delay": {
		{Canonical: "time", Label: "Time", Millis: true},
		{Canonical: "feedback", Label: "Feedback"},
		{Canonical: "bass", Label: "Bass"},
		{Canonical: "treble", Label: "Treble"},
		{Canonical: "mix", Label: "Mix"},
	},
	"Spring": {
		{Canonical: "decay", Label: "Reverb"},
		{Canonical: "tone", Label: "Tone"},
		{Canonical: "mix", Label: "Mix"},
	},
	"Hall":  reverbModel("Decay"),
	"Plate": reverbModel("Decay"),
	"Room":  reverbModel("Decay"),
}

// reverbModel is the knob set the hall, plate and room models share.
func reverbModel(lengthLabel string) []Knob {
	return []Knob{
		{Canonical: "decay", Label: lengthLabel},
		{Canonical: "predelay", Label: "Pre-Delay", Millis: true},
		{Canonical: "tone", Label: "Tone"},
		{Canonical: "mix", Label: "Mix"},
	}
}

// ModelKnobs returns the knobs a THR effect model has, in THR Remote's order.
func ModelKnobs(model string) ([]Knob, bool) {
	ks, ok := modelKnobs[model]
	return ks, ok
}

// Values is a module's knob settings, read by the neutral knob name.
type Values interface {
	ValueOf(canonical string) int
}

// knobsOf lists a model's knobs at the values it was given, and fills the ones
// nobody set with noon so the card is a dial-in sheet. A model nobody selected
// has no knobs.
func knobsOf(model string, v Values) []knob {
	spec, ok := modelKnobs[model]
	if !ok {
		return nil
	}
	out := make([]knob, 0, len(spec))
	for _, k := range spec {
		out = append(out, knob{k.cardName(), v.ValueOf(k.Canonical)})
	}
	return noonSet(out...)
}

// cardName is the knob's name on the setup card, with the unit when it has one.
func (k Knob) cardName() string {
	if k.Millis {
		return k.Label + " (ms)"
	}
	return k.Label
}

func (m ModParams) ValueOf(canonical string) int {
	switch canonical {
	case "speed":
		return m.Speed
	case "depth":
		return m.Depth
	case "predelay":
		return m.PreDelay
	case "feedback":
		return m.Feedback
	case "mix":
		return m.Mix
	}
	return Unset
}

func (e EchoParams) ValueOf(canonical string) int {
	switch canonical {
	case "time":
		return e.Time
	case "feedback":
		return e.Feedback
	case "bass":
		return e.Bass
	case "treble":
		return e.Treble
	case "mix":
		return e.Mix
	}
	return Unset
}

func (r ReverbParams) ValueOf(canonical string) int {
	switch canonical {
	case "decay":
		return r.Decay
	case "predelay":
		return r.PreDelay
	case "tone":
		return r.Tone
	case "mix":
		return r.Mix
	}
	return Unset
}

// noonSet keeps every knob, filling unset ones with the neutral noon position
// (Noon on the 0-100 scale) and marking them, so the card is a self-contained
// instruction card: every knob has a dial-in value.
func noonSet(pairs ...knob) []knob {
	out := make([]knob, 0, len(pairs))
	for _, p := range pairs {
		if p.value < 0 {
			p.value = Noon
			p.name += " (noon)"
		}
		out = append(out, p)
	}
	return out
}

func ampKnobs(a AmpParams) []knob {
	return noonSet(
		knob{"Gain", a.Gain},
		knob{"Master", a.Master},
		knob{"Bass", a.Bass},
		knob{"Mid", a.Mid},
		knob{"Treble", a.Treble},
	)
}

func compressorKnobs(c CompressorParams) []knob {
	return noonSet(
		knob{"Sustain", c.Sustain},
		knob{"Level", c.Level},
	)
}

func gateKnobs(g GateParams) []knob {
	return noonSet(
		knob{"Threshold", g.Threshold},
		knob{"Decay", g.Decay},
	)
}

func levelKnobs(l Levels) []knob {
	return noonSet(
		knob{"Guitar", l.Guitar},
		knob{"Audio", l.Audio},
	)
}
