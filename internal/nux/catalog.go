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

// InspiredBy returns the real hardware a model emulates: the NUX model list
// where it names the gear, the community list transcribed into
// catalog_data.go where it is silent, and the hand-written supplement for what
// neither documents.
func InspiredBy(e Effect) string {
	if hardware := modelListInspiredBy[e.Name]; hardware != "" {
		return hardware
	}
	if e.InspiredBy != "" {
		return e.InspiredBy
	}
	return supplementalInspiredBy[e.Name]
}

// modelListInspiredBy is the hardware NUX's own model list for the unit (MP-3
// MODELS, October 2024) names for each model, transcribed: the vendor naming
// what its models stand for. It outranks the community list because that list
// was transcribed from another NUX unit (the MG-30), which gives the same
// model name different gear in places: its "Super Rvb" is a Fender Supersonic
// where the Mighty's is a '65 Super Reverb, its "Brit 2000" a JTM2000 where
// the Mighty's is a JCM2000 DSL 100. A model the list leaves blank keeps the
// community answer.
//
// A cabinet's speaker configuration comes from the list's type column, because
// the matcher pairs cabinets by it, and a bass cabinet says so in words.
var modelListInspiredBy = map[string]string{
	// Amplifier head.
	"Jazz Clean":  "Roland JC-120",
	"Deluxe Rvb":  "Fender '65 Deluxe Reverb",
	"Bass Mate":   "Fender '59 Bassman",
	"Tweedy":      "Fender Blues Deluxe",
	"Twin Reverb": "Fender '65 Twin Reverb",
	"Hiwire":      "Hiwatt Custom 100 DR103",
	"Cali Crunch": "Mesa/Boogie Mark I",
	"Class A15":   "Vox AC15",
	"Class A30":   "Vox AC30",
	"Plexi 100":   "Marshall JTM 45/100",
	"Plexi 45":    "Marshall JTM 45 2245",
	"Brit 800":    "Marshall JCM800 2203",
	"1987x50":     "Marshall 1987X",
	"Slo 100":     "Soldano SLO-100 Classic",
	"Fireman HBE": "Friedman BE-100",
	"Dual Rect":   "Mesa/Boogie Dual Rectifier",
	"DIE VH4":     "Diezel VH4",
	"Vibro King":  "Fender Vibro-King",
	"Budda":       "Budda Superdrive 18",
	"Mr. Z38":     "Dr. Z Maz 38 Senior",
	"Super Rvb":   "Fender '65 Super Reverb",
	"Brit Blues":  "Marshall 1962 Bluesbreaker",
	"Match D30":   "Matchless C-30",
	"Brit 2000":   "Marshall JCM2000 DSL 100",
	"Uber HiGain": "Bogner Uberschall EL34",
	"AGL":         "Aguilar Tone Hammer 500",
	"MLD":         "NUX NBP-5",
	"Optima Air":  "NUX NAI-5",
	"Stageman":    "NUX AC-50",

	// Compressor, drive and equaliser heads.
	"Noise Gate":    "Boss NF-1",
	"Rose Comp":     "Ross Compressor",
	"K Comp":        "Keeley C4",
	"Distortion+":   "MXR Distortion +",
	"RC Boost":      "Xotic RC Booster",
	"AC Boost":      "Xotic AC Booster",
	"Dist One":      "Boss DS-1",
	"T Screamer":    "Ibanez TS9",
	"Blues Drive":   "Boss BD-2",
	"Morning Drive": "JHS Morning Glory",
	"Eat Dist":      "Pro Co RAT",
	"Red Dirt":      "Keeley Red Dirt",
	"Crunch":        "JHS Angry Charlie",
	"Muff Fuzz":     "EHX Nano Big Muff Pi",
	"ST Singer":     "NUX Steel Singer",
	"6-Band":        "Boss GE-6",
	"10-Band":       "MXR M108",

	// Modulation, delay and reverb heads.
	"CE-1":          "Boss CE-1",
	"CE-2":          "Boss CE-2",
	"ST Chorus":     "MXR M134 Vintage",
	"Vibrato":       "Boss VB-2",
	"Flanger":       "Boss BF-3",
	"Phase 90":      "MXR Phase 90",
	"Phase 100":     "MXR Phase 100",
	"S.C.F.":        "TCE SCF",
	"U-Vibe":        "Dunlop UV-1",
	"Tremolo":       "Boss TR-2",
	"Rotary":        "Strymon Lex",
	"SCH-1":         "Arion SCH-1",
	"Mono Octave":   "TCE Sub 'n' Up",
	"Analog":        "Boss DM-2",
	"Digital Delay": "Boss DD-7",
	"Modulation":    "Ibanez DML10",
	"Tape Echo":     "NUX Tape Core",
	"Pan Delay":     "Ibanez DPL10",
	"Hall":          "Lexicon 480L",
	"Spring":        "Boss FRV-1",
	"Shimmer":       "Neunaber Seraphim",
	"Damp":          "Neunaber Wet",

	// Cabinet head. The speaker configuration is the list's type column.
	"JZ120":        "Roland JC-120 2x12 cabinet",
	"DR112":        "Fender Deluxe Reverb 1x12 cabinet",
	"TR212":        "Fender Twin Reverb 2x12 cabinet",
	"HIWIRE412":    "Hiwatt SE4123F 4x12 cabinet",
	"GB412":        "Marshall 1960BX 4x12 cabinet",
	"CALI 112":     "Mesa/Boogie Mark I 1x12 cabinet",
	"A112":         "Vox AC15 1x12 cabinet",
	"M1960AX":      "Marshall 1960AX 4x12 cabinet",
	"M1960AV":      "Marshall 1960AV 4x12 cabinet",
	"M1960TV":      "Marshall 1960TV 4x12 cabinet",
	"SLO412":       "Soldano Custom Slant Snake 4x12 cabinet",
	"FIREMAN 412":  "Friedman 412 4x12 cabinet",
	"RECT 412":     "Mesa/Boogie Standard Rectifier 4x12 cabinet",
	"DIE412":       "Diezel 412RV 4x12 cabinet",
	"MATCH212":     "Matchless C-30 2x12 cabinet",
	"UBER412":      "Bogner Ubercab 412 X-Pattern 4x12 cabinet",
	"BS410":        "Fender '59 Bassman 4x10 cabinet",
	"A212":         "Vox AC30 2x12 cabinet",
	"M1960AHW":     "Marshall 1960AHW 4x12 cabinet",
	"M1936":        "Marshall 1936 2x12 cabinet",
	"BUDDA112":     "Budda Superdrive 18 1x12 cabinet",
	"Z212":         "Dr. Z Maz 38 Senior 2x12 cabinet",
	"SUPERVERB410": "Fender '65 Super Reverb 4x10 cabinet",
	"VIBROKING310": "Fender Vibro-King 3x10 cabinet",
	"AGL_DB810":    "Aguilar DB 810 8x10 bass cabinet",
	"AMP_SV212":    "Ampeg SVT-212AV 2x12 bass cabinet",
	"AMP_SV410":    "Ampeg SVT-410HE 4x10 bass cabinet",
	"AMP_SV810":    "Ampeg SVT-810E 8x10 bass cabinet",
	"BASSGUY410":   "Fender Rumble 410 4x10 bass cabinet",
	"EDEN410":      "Eden D410XST 4x10 bass cabinet",
	"MKB410":       "Markbass STD104HF 4x10 bass cabinet",
	"G-J15":        "Gibson J-15 acoustic IR",
	"M-D45":        "Martin D-45 acoustic IR",
}

// supplementalInspiredBy fills the models neither the model list nor the
// community lists document. Each string names the gear the model's own name
// stands for — the brand and the speaker configuration a cabinet's name
// encodes — which is what lets the model travel to another device in this
// tool. Everything here is a factual attribution, written for this catalog.
var supplementalInspiredBy = map[string]string{
	// An acoustic body profile the model list names without saying what it
	// stands for.
	"G-HBIRD": "Gibson Hummingbird acoustic IR",
}

// Aliases returns the other names a model goes by.
func Aliases(e Effect) []string {
	return append([]string(nil), modelAliases[e.Name]...)
}

// modelAliases lists the names the Mighty's models are also known by: the
// designation the same gear carries elsewhere where NUX's list writes it
// differently, and the way a player writes it. They say nothing new about the
// hardware — they are more names for what InspiredBy names — and are what lets
// another catalog's name and a sloppy query both land on the model. Each entry
// is a factual attribution: a Matchless C-30 is the DC-30, the JTM 45/100 is
// the 100W Super Lead, a 1962 Bluesbreaker is a JTM45 combo.
var modelAliases = map[string][]string{
	// Amplifier head.
	"Jazz Clean":  {"Roland JC-120 Jazz Chorus"},
	"Deluxe Rvb":  {"Fender Deluxe Reverb"},
	"Bass Mate":   {"Fender Bassman"},
	"Tweedy":      {"Fender Tweed Deluxe"},
	"Twin Reverb": {"Fender Twin Reverb"},
	"Hiwire":      {"Hiwatt DR103"},
	"Plexi 100":   {"Marshall Super Lead 100W"},
	"Plexi 45":    {"Marshall JTM45"},
	"Slo 100":     {"Soldano SLO100"},
	"Fireman HBE": {"Friedman HBE"},
	"Mr. Z38":     {"Dr. Z Maz 38"},
	"Super Rvb":   {"Fender Super Reverb"},
	"Brit Blues":  {"Marshall JTM45 Bluesbreaker"},
	"Match D30":   {"Matchless DC30"},
	"Brit 2000":   {"Marshall JCM2000"},

	// The one effect a player asks for by its pedal's own name.
	"T Screamer": {"Tube Screamer"},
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
