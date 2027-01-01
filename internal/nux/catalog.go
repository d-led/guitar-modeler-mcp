package nux

import (
	"math"
	"strings"
)

// The heads a preset places blocks in. The payload's head bytes are the head
// offsets below; the two fixed never-reordered heads (the wah and the send /
// return loop) have no model of their own and are not part of the chain.
const (
	HeadAmp     = "amp"
	HeadCab     = "cab"
	HeadComp    = "comp"
	HeadEFX     = "efx"
	HeadEQ      = "eq"
	HeadGate    = "gate"
	HeadMod     = "mod"
	HeadDelay   = "delay"
	HeadReverb  = "reverb"
	HeadWah     = "wah"
	ampCategory = "Bass"
)

// Heads returns the modeled block heads in payload order (head byte 0..9).
func Heads() []Head {
	return append([]Head(nil), heads...)
}

// HeadByKey returns the head with the given key ("amp", "cab", …).
func HeadByKey(key string) (Head, bool) {
	for _, h := range heads {
		if strings.EqualFold(h.Key, key) {
			return h, true
		}
	}
	return Head{}, false
}

// HeadAt returns the head whose byte offset in the payload is index.
func HeadAt(index int) (Head, bool) {
	for _, h := range heads {
		if h.Index == index {
			return h, true
		}
	}
	return Head{}, false
}

// Effects returns every model on a head, in wire-index order.
func Effects(head string) []Effect {
	out := make([]Effect, 0, len(effects))
	for _, e := range effects {
		if strings.EqualFold(e.Head, head) {
			out = append(out, e)
		}
	}
	return out
}

// Amps returns the amplifier models (the amp head holds both guitar and bass
// amps, and the acoustic preamps).
func Amps() []Effect { return Effects(HeadAmp) }

// Cabs returns the cabinet models.
func Cabs() []Effect { return Effects(HeadCab) }

// EffectByName looks a model up across every head. The catalog names are
// unique, so the answer is the one model the device shows for that name.
func EffectByName(name string) (Effect, bool) {
	q := strings.TrimSpace(name)
	for _, e := range effects {
		if strings.EqualFold(e.Name, q) {
			return e, true
		}
	}
	return Effect{}, false
}

// EffectOn returns the model at a wire index on a head.
func EffectOn(head string, index int) (Effect, bool) {
	for _, e := range effects {
		if strings.EqualFold(e.Head, head) && e.Index == index {
			return e, true
		}
	}
	return Effect{}, false
}

// IsBassAmp reports whether a model stands for a bass amplifier, which is what
// makes it a bass amp block in the neutral preset.
func IsBassAmp(name string) bool {
	e, ok := EffectByName(name)
	return ok && e.Category == ampCategory
}

// InspiredBy returns the real hardware a model emulates: the catalog string
// where the community lists state one, otherwise the hand-written supplement.
func InspiredBy(e Effect) string {
	if e.InspiredBy != "" {
		return e.InspiredBy
	}
	return supplementalInspiredBy[e.Name]
}

// supplementalInspiredBy fills the models the MIT catalogs leave
// undocumented. Each string names the gear the model's own name stands for —
// the brand and the speaker configuration a cabinet's name encodes — which is
// what lets the model travel to another device in this tool. Everything here
// is a factual attribution, written for this catalog.
var supplementalInspiredBy = map[string]string{
	// Cabinets the community lists omit. The speaker configuration is the part
	// a cabinet's name already states, and the matcher needs it to travel.
	"HIWIRE412":    "Hiwatt 4x12 cabinet",
	"CALI 112":     "Mesa/Boogie 1x12 cabinet",
	"A112":         "Vox 1x12 cabinet",
	"M1960AX":      "Marshall 1960A 4x12 cabinet",
	"M1960AV":      "Marshall 1960AV 4x12 cabinet",
	"M1960TV":      "Marshall 1960TV 4x12 cabinet",
	"M1960AHW":     "Marshall 1960AHW 4x12 cabinet",
	"M1936":        "Marshall 1936 2x12 cabinet",
	"SLO412":       "Soldano 4x12 cabinet",
	"FIREMAN 412":  "Friedman 4x12 cabinet",
	"RECT 412":     "Mesa/Boogie Rectifier 4x12 cabinet",
	"DIE412":       "Diezel 4x12 cabinet",
	"MATCH212":     "Matchless 2x12 cabinet",
	"UBER412":      "Bogner 4x12 cabinet",
	"BUDDA112":     "Budda 1x12 cabinet",
	"Z212":         "Dr. Z 2x12 cabinet",
	"SUPERVERB410": "Fender Super Reverb 4x10 cabinet",
	"VIBROKING310": "Fender Vibro-King 3x10 cabinet",

	// Effects the community lists leave blank; "Mono Octave", "Phi Delay" and
	// "Damp" have no documented original.
	"ST Singer": "Vertex Steel String overdrive",
}

// Value returns what a stored payload byte means for this parameter, in its
// own unit: a percentage, decibels, seconds, hertz or an option index.
func (d ParamDef) Value(b byte) float64 {
	switch d.Kind {
	case FormatDecibel, FormatHertz:
		return d.Min + (float64(b)/100)*(d.Max-d.Min)
	case FormatTempo:
		return d.tempoSeconds(b)
	case FormatHertzLog:
		lo, hi := math.Log10(d.FreqLo), math.Log10(d.FreqHi)
		return math.Pow(10, lo+(hi-lo)*float64(b)/100)
	case FormatPercent, FormatSwitch:
		return float64(b)
	}
	return float64(b)
}

// Byte is the payload position for a value in the parameter's own unit — the
// inverse of Value — rounded and clamped to the 0..100 range the payload has.
func (d ParamDef) Byte(value float64) byte {
	var pos float64
	switch d.Kind {
	case FormatDecibel, FormatHertz:
		pos = (value - d.Min) / (d.Max - d.Min) * 100
	case FormatTempo:
		pos = d.tempoByte(value)
	case FormatHertzLog:
		lo, hi := math.Log10(d.FreqLo), math.Log10(d.FreqHi)
		pos = (math.Log10(value) - lo) / (hi - lo) * 100
	case FormatPercent, FormatSwitch:
		pos = value
	}
	return byte(math.Round(clamp(pos, 0, 100))) // #nosec G115 -- clamped to 0..100
}

// tempoSeconds reads the byte as a position in the parameter's tempo table,
// piecewise-linearly, in seconds.
func (d ParamDef) tempoSeconds(b byte) float64 {
	table := d.TempoTable
	if len(table) < 2 {
		return 0
	}
	pos := float64(b) / 100 * float64(len(table)-1)
	i := int(math.Floor(pos))
	if i >= len(table)-1 {
		return table[len(table)-1]
	}
	frac := pos - float64(i)
	return table[i]*(1-frac) + table[i+1]*frac
}

// tempoByte is the inverse of tempoSeconds: the table position for a time in
// seconds, clamped at both ends.
func (d ParamDef) tempoByte(seconds float64) float64 {
	table := d.TempoTable
	if len(table) < 2 || seconds <= table[0] {
		return 0
	}
	for i := 0; i+1 < len(table); i++ {
		if seconds <= table[i+1] {
			frac := (seconds - table[i]) / (table[i+1] - table[i])
			return (float64(i) + frac) / float64(len(table)-1) * 100
		}
	}
	return 100
}

func clamp(value, low, high float64) float64 {
	return math.Min(high, math.Max(low, value))
}
