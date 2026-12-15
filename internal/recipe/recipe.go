// Package recipe turns a tone profile into the device-independent ingredients
// a preset is built from: the gain character, the drive family and the
// time-based effects, each with the profile evidence that named it. It does
// not choose device models or knob values; the catalog and the per-device
// design tools do that.
package recipe

import (
	"fmt"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
)

// Ingredient is one part of the tone, named with the cookbook's vocabulary
// (block kind plus a feature tag) so a device catalog can match it.
type Ingredient struct {
	Kind string `json:"kind"` // amp, bassamp or fx
	Tag  string `json:"tag"`  // clean, edge, crunch, highgain, drive, fuzz, delay, reverb, tremolo
	// Name is the model the ingredient was harvested from, when it came off a
	// device: the recipe keeps the identity so another device can be offered the
	// hardware it stands for rather than only its class.
	Name string `json:"name,omitempty"`
	// Ref is the hardware that model emulates, in the source device's words.
	Ref        string  `json:"ref,omitempty"`
	Reason     string  `json:"reason"`
	Confidence float64 `json:"confidence"`
	// Params are the measured values behind the ingredient, in canonical units,
	// so a device block can be set from numbers rather than from the reason
	// sentence. Keys come from a fixed vocabulary (see ParamNames): an effect
	// carries the ones its tag has.
	Params map[string]float64 `json:"params,omitempty"`
}

// The parameter vocabulary, keyed by canonical name. A device block is set from
// these; the unit is the one the name carries.
const (
	// ParamTimeMS is a delay's spacing between repeats, in milliseconds.
	ParamTimeMS = "time_ms"
	// ParamFeedbackDB is a delay's repeat-to-repeat level drop, in dB.
	ParamFeedbackDB = "feedback_db"
	// ParamResonance is a modulation effect's feedback, in per cent of the knob's
	// travel: on a flanger or a phaser the same knob is resonance, not a repeat
	// level, and a percentage of it is no decibel value.
	ParamResonance = "resonance"
	// ParamWetDB is a delay's first repeat against the dry note, in dB.
	ParamWetDB = "wet_db"
	// ParamRT60S is a reverb's time to fall 60 dB, in seconds.
	ParamRT60S = "rt60_s"
	// ParamDamping is a reverb's high-band decay time over the low band's.
	ParamDamping = "damping"
	// ParamRateHz is a tremolo's rate, in Hz.
	ParamRateHz = "rate_hz"
	// ParamDepth is a tremolo's depth, 0-1.
	ParamDepth = "depth"
	// ParamFlatness is the spectral flatness that named a fuzz.
	ParamFlatness = "flatness"
	// The amp's front panel, in per cent of each knob's own range. A recipe
	// harvested from a preset carries these, so re-applying it returns the dial
	// and not only the shape of the chain.
	ParamGain     = "gain"
	ParamBass     = "bass"
	ParamMid      = "mid"
	ParamTreble   = "treble"
	ParamPresence = "presence"
)

// IsToneKnob reports whether a canonical name is one of the amp front-panel
// knobs a recipe carries, so the reader and the writer cannot disagree about
// which knobs a dial is made of.
func IsToneKnob(canonical string) bool {
	for _, name := range ToneParams() {
		if name == canonical {
			return true
		}
	}
	return false
}

// ToneParams lists the amp front-panel knobs a recipe can carry.
func ToneParams() []string {
	return []string{ParamGain, ParamBass, ParamMid, ParamTreble, ParamPresence}
}

// ParamNames lists the whole vocabulary, so a consumer can reject a key it does
// not know instead of silently ignoring a setting.
func ParamNames() []string {
	return append([]string{ParamTimeMS, ParamFeedbackDB, ParamResonance, ParamWetDB, ParamRT60S, ParamDamping,
		ParamRateHz, ParamDepth, ParamFlatness}, ToneParams()...)
}

// ParamUnits is the unit each parameter is measured in. A device knob takes the
// value only when it takes the same unit: milliseconds of delay time and seconds
// of decay travel exactly, while a repeat level in dB has no device equivalent in
// per cent, so it is reported and not converted.
func ParamUnits() map[string]string {
	return map[string]string{
		ParamTimeMS:     "ms",
		ParamFeedbackDB: "dB",
		ParamResonance:  "%",
		ParamWetDB:      "dB",
		ParamRT60S:      "s",
		ParamDamping:    "ratio",
		ParamRateHz:     "Hz",
		ParamDepth:      "ratio",
		ParamFlatness:   "ratio",
		ParamGain:       "%",
		ParamBass:       "%",
		ParamMid:        "%",
		ParamTreble:     "%",
		ParamPresence:   "%",
	}
}

// Recipe is the device-independent half of a preset.
type Recipe struct {
	GainClass   string       `json:"gain_class"` // clean, edge, crunch, highgain or unknown
	Instrument  string       `json:"instrument"`
	Ingredients []Ingredient `json:"ingredients"`
	Playing     string       `json:"playing,omitempty"`
	// TempoBPM is the number behind Playing when an echo is measured against
	// the beat. A device with a tempo field stores it, so the echo the recipe
	// calculated and the tempo the device counts are the same one.
	TempoBPM  float64  `json:"tempo_bpm,omitempty"`
	Uncertain []string `json:"uncertain,omitempty"`
}

// Gain thresholds in harmonic richness: the energy above the fundamental
// relative to it, in dB.
const (
	cleanMaxDB  = 3
	edgeMaxDB   = 8
	crunchMaxDB = 15

	// Harmonic slope bands, in dB per octave of harmonic number, from the
	// EGFxSet corpus (scripts/audio-corpus.sh): a clean Stratocaster measured
	// -29 to -21, a RAT2 at distortion full -14 to -8, with no overlap. A
	// steeper slope is a darker, cleaner harmonic series; a shallow one means
	// the harmonics keep their level, which is what clipping does.
	slopeHighgainDBOct = -12
	slopeCrunchDBOct   = -16
	slopeEdgeDBOct     = -20
	// crestSquashedDB is the crest factor below which the peaks were flattened
	// by something in the chain. On the corpus 5% of clean clips sit under it
	// while 78% of the tube-screamer clips do, so it decides on its own only
	// for a class that is otherwise too low: a take whose peaks are gone is
	// not clean, whatever its harmonics do.
	crestSquashedDB = 4
)

// Crest thresholds in dB of peak above RMS. Distortion lifts the RMS towards the
// peaks, so the crest falls as a take is driven: a plucked note keeps its 12 dB
// or more, an amp that is only just breaking up holds 9, and anything squashed
// below that has been clipped.
const (
	crestCleanMinDB = 12
	crestEdgeMinDB  = 9
)

// Crest thresholds for an amp or mic take, in the same decibels.
//
// The slope bands above were fitted on DI clips, where a pedal is the only thing
// between the string and the converter. A cabinet rolls the harmonics off: on a
// THR-II 10 CRUNCH CLASSIC at drive 60 the slope measured -21.9 dB/oct with the
// American 2x12 against -16.5 dB/oct with the cab bypassed, while the crest
// held at 14.9 against 15.5. That is why an amp take is classed by the crest
// factor, which walks with the drive: 24.2 dB at drive 20, 14.3 at 60, 12.8 at
// 80, 9.3 at 100 on the neck single coil, with CLEAN CLASSIC at 24.1 and HI
// GAIN MODERN at 10.2; the same ladder on the bridge humbucker read 25.0, 15.3
// and 9.1. The two lines sit in those gaps.
const (
	ampCrestCleanMinDB  = 18
	ampCrestCrunchMinDB = 11
)

// fuzzFlatness is the Wiener entropy above which the spectrum is noisy enough
// to be a fuzz rather than a tonally clipped distortion.
const fuzzFlatness = 0.15

// FromProfile names the ingredients a profile implies. Every decision cites
// the measurement behind it, so an agent can explain the recipe and a human
// can disagree with a number rather than with a mood.
func FromProfile(p audio.Profile) Recipe {
	gain := gainClass(p)
	r := Recipe{
		GainClass:  gain,
		Instrument: instrumentOf(p),
		Playing:    playing(p),
		Uncertain:  append([]string(nil), p.Uncertain...),
	}

	r.Ingredients = append(r.Ingredients, ampIngredients(p, gain)...)
	r.Ingredients = append(r.Ingredients, effectIngredients(p)...)
	if gain == "unknown" {
		r.Uncertain = append(r.Uncertain, "gain")
	}
	return r
}

// gainClass names the gain character a take was played with. An amp or mic take
// is classed by its crest factor, because a cabinet steepens the slope past the
// crunch line whatever the drive (see ampCrestCleanMinDB). A DI take is classed
// by the harmonic slope, because the sum of harmonics does not separate a clean
// guitar from a distortion: both are dominated by their first five harmonics,
// and a RAT2 and a clean Stratocaster both measured about 0 dB of richness on
// the EGFxSet corpus. Richness decides when there is no slope, which is what an
// older profile carries. Either way the crest factor overrules a high class
// when the transients are still there, because only a driven amp flattens its
// peaks.
func gainClass(p audio.Profile) string {
	if isAmpCapture(p) {
		return classFromAmpCrest(p)
	}
	class := classFromSlopeOrRichness(p)
	if class == "unknown" {
		return class
	}
	if crest := p.Gain.CrestFactorDB; crest.Valid() {
		class = cappedByCrest(class, crest.Value)
	}
	return class
}

// isAmpCapture reports whether the take went through an amp and a cabinet.
func isAmpCapture(p audio.Profile) bool {
	return p.Provenance.Input == audio.InputAmp || p.Provenance.Input == audio.InputMic
}

// classFromAmpCrest reads an amp or mic take off the crest factor, and falls
// back to the DI rule for a profile that carries no crest.
func classFromAmpCrest(p audio.Profile) string {
	crest := p.Gain.CrestFactorDB
	if !crest.Valid() {
		return classFromSlopeOrRichness(p)
	}
	switch {
	case crest.Value >= ampCrestCleanMinDB:
		return "clean"
	case crest.Value >= ampCrestCrunchMinDB:
		return "crunch"
	}
	return "highgain"
}

// classFromSlopeOrRichness decides whether a take is driven at all and, when it
// is, how hard. The corpus is blunt about the first half: a harmonic slope
// shallower than slopeCrunchDBOct, or peaks that were squashed under
// crestSquashedDB, reads as driven for 99.8% of the pedal clips and for 4.8% of
// the clean ones. Either signal alone is worse - the slope alone takes 8% of the
// clean clips, and the crest alone misses most of a tube screamer's.
func classFromSlopeOrRichness(p audio.Profile) string {
	slope := p.Gain.HarmonicSlopeDBOct
	if !slope.Valid() {
		if richness := p.Gain.HarmonicRichnessDB; richness.Valid() {
			return classFromRichness(richness.Value)
		}
		return "unknown"
	}
	driven := slope.Value > slopeCrunchDBOct
	if crest := p.Gain.CrestFactorDB; crest.Valid() && crest.Value < crestSquashedDB {
		driven = true
	}
	if !driven {
		return "clean"
	}
	return classFromSlope(slope.Value)
}

// classFromSlope reads the gain character off how fast the harmonics fall.
func classFromSlope(slopeDBOct float64) string {
	switch {
	case slopeDBOct > slopeHighgainDBOct:
		return "highgain"
	case slopeDBOct > slopeCrunchDBOct:
		return "crunch"
	case slopeDBOct > slopeEdgeDBOct:
		return "edge"
	default:
		return "clean"
	}
}

// classFromRichness is the gain character the harmonic content alone implies.
func classFromRichness(richness float64) string {
	switch {
	case richness < cleanMaxDB:
		return "clean"
	case richness < edgeMaxDB:
		return "edge"
	case richness < crunchMaxDB:
		return "crunch"
	default:
		return "highgain"
	}
}

// cappedByCrest lowers a class whose gain the crest factor does not support: a
// tall crest is a take nobody squashed, whatever its harmonics say.
func cappedByCrest(class string, crestDB float64) string {
	switch {
	case class == "highgain" && crestDB >= crestCleanMinDB:
		return "edge"
	case class == "highgain" && crestDB >= crestEdgeMinDB:
		return "crunch"
	case class == "crunch" && crestDB >= crestCleanMinDB:
		return "edge"
	}
	return class
}

// ampIngredients names the amp block, or the bass amp for a bass profile.
func ampIngredients(p audio.Profile, gain string) []Ingredient {
	if gain == "unknown" {
		return nil
	}
	kind := cookbook.KindAmp
	if p.Instrument.Class == "bass" {
		kind = cookbook.KindBassAmp
	}
	reason, measured := ampMeasurement(p)
	return []Ingredient{{
		Kind:       kind,
		Tag:        gain,
		Reason:     reason,
		Confidence: measured.Confidence,
	}}
}

// ampMeasurement names the measure the amp class was read from, with its
// confidence: the crest factor for an amp or mic take, the harmonic slope for a
// DI take, and richness for a profile that carries no slope.
func ampMeasurement(p audio.Profile) (string, audio.Measurement) {
	crest := p.Gain.CrestFactorDB
	if isAmpCapture(p) && crest.Valid() {
		return fmt.Sprintf("crest factor %.1f dB", crest.Value), crest
	}
	slope := p.Gain.HarmonicSlopeDBOct
	if slope.Valid() {
		return fmt.Sprintf("harmonic slope %.1f dB/oct", slope.Value), slope
	}
	richness := p.Gain.HarmonicRichnessDB
	return fmt.Sprintf("harmonic richness %.1f dB", richness.Value), richness
}

// effectIngredients names the drive family and the time-based effects the
// profile actually measured. The amp's gain class already covers the gain, so
// no separate drive block is named: the profile cannot tell a pedal's gain
// from the amp's.
func effectIngredients(p audio.Profile) []Ingredient {
	var ingredients []Ingredient

	if flatness := p.Gain.SpectralFlatness; flatness.Valid() && flatness.Value >= fuzzFlatness {
		ingredients = append(ingredients, effect("fuzz", fmt.Sprintf("spectral flatness %.2f", flatness.Value),
			flatness.Confidence, named{ParamFlatness, flatness}))
	}

	if delay := p.FX.DelayMS; delay.Valid() {
		ingredients = append(ingredients, delayIngredient(p, delay))
	}
	if tremolo := p.FX.TremoloRateHz; tremolo.Valid() {
		reason := fmt.Sprintf("%.1f Hz", tremolo.Value)
		if depth := p.FX.TremoloDepth; depth.Valid() {
			reason += fmt.Sprintf(", depth %.2f", depth.Value)
		}
		ingredients = append(ingredients, effect("tremolo", reason, tremolo.Confidence,
			named{ParamRateHz, tremolo}, named{ParamDepth, p.FX.TremoloDepth}))
	}
	return append(ingredients, reverbOf(p)...)
}

const (
	// minGapLevelDB is how far below the notes a gap may sit and still count as
	// filled with a room. A dry performance leaves them 15 dB down or more.
	minGapLevelDB = -12
	// minReverbRT60S is the shortest decay that is a room rather than a note
	// stopping. A dry loop that gates its notes fits 0.18 s on the tail of the
	// note itself, which is not a reverb setting a player would dial.
	minReverbRT60S = 0.3
)

// delayIngredient names the echo with the numbers behind it: the spacing always,
// and the repeat level only when the repeats separated enough to time it.
func delayIngredient(p audio.Profile, delay audio.Measurement) Ingredient {
	reason := fmt.Sprintf("%.0f ms between repeats", delay.Value)
	if feedback := p.FX.FeedbackDB; feedback.Valid() {
		reason += fmt.Sprintf(", %.0f dB per repeat", feedback.Value)
	}
	if mix := p.FX.WetMixDB; mix.Valid() {
		reason += fmt.Sprintf(", %.0f dB wet", mix.Value)
	}
	return effect("delay", reason, delay.Confidence,
		named{ParamTimeMS, delay},
		named{ParamFeedbackDB, p.FX.FeedbackDB},
		named{ParamWetDB, p.FX.WetMixDB})
}

// reverbOf names the room the profile found. A tail a note-off exposed gives
// the decay itself; material that never exposes one is read from the level the
// room leaves standing in the gaps between notes.
func reverbOf(p audio.Profile) []Ingredient {
	if reverb := p.FX.ReverbRT60S; reverb.Valid() {
		if reverb.Value < minReverbRT60S {
			return nil
		}
		reason := fmt.Sprintf("RT60 %.1f s", reverb.Value)
		if damping := p.FX.DampingRatio; damping.Valid() {
			reason += fmt.Sprintf(", highs decay at %.2f of the lows", damping.Value)
		}
		return []Ingredient{effect("reverb", reason, reverb.Confidence,
			named{ParamRT60S, reverb}, named{ParamDamping, p.FX.DampingRatio})}
	}
	gap := p.FX.GapLevelDB
	if !gap.Valid() || gap.Value <= minGapLevelDB {
		return nil
	}
	// The gaps say a room is there and not how long it rings, so this ingredient
	// carries the level and no decay time: a device is set from what was measured.
	reason := fmt.Sprintf("the gaps sit only %.1f dB below the notes, which a room or a delay would both do", -gap.Value)
	return []Ingredient{fx("reverb", reason, gap.Confidence)}
}

// named is one canonical parameter and the measurement it came from.
type named struct {
	name  string
	value audio.Measurement
}

// effect is one fx ingredient with the measured parameters it can carry.
func effect(tag, reason string, confidence float64, params ...named) Ingredient {
	ingredient := fx(tag, reason, confidence)
	for _, param := range params {
		if !param.value.Valid() {
			continue
		}
		if ingredient.Params == nil {
			ingredient.Params = map[string]float64{}
		}
		ingredient.Params[param.name] = param.value.Value
	}
	return ingredient
}

// fx is one effect ingredient with no parameters of its own.
func fx(tag, reason string, confidence float64) Ingredient {
	return Ingredient{Kind: cookbook.KindFX, Tag: tag, Reason: reason, Confidence: confidence}
}

// instrumentOf normalises the instrument class.
func instrumentOf(p audio.Profile) string {
	switch p.Instrument.Class {
	case "guitar", "bass", "acoustic":
		return p.Instrument.Class
	}
	return "unknown"
}

// playing turns a confident pickup position into the instruction a player
// needs, because a pickup is not a device setting.
func playing(p audio.Profile) string {
	switch p.Pickup.Position {
	case audio.PositionBridge, audio.PositionMiddle, audio.PositionNeck:
		return "play on the " + string(p.Pickup.Position) + " pickup"
	}
	return ""
}
