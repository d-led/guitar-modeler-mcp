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
	Kind       string  `json:"kind"` // amp, bassamp or fx
	Tag        string  `json:"tag"`  // clean, edge, crunch, highgain, drive, fuzz, delay, reverb, tremolo
	Reason     string  `json:"reason"`
	Confidence float64 `json:"confidence"`
}

// Recipe is the device-independent half of a preset.
type Recipe struct {
	GainClass   string       `json:"gain_class"` // clean, edge, crunch, highgain or unknown
	Instrument  string       `json:"instrument"`
	Ingredients []Ingredient `json:"ingredients"`
	Playing     string       `json:"playing,omitempty"`
	Uncertain   []string     `json:"uncertain,omitempty"`
}

// Gain thresholds in harmonic richness: the energy above the fundamental
// relative to it, in dB.
const (
	cleanMaxDB  = 3
	edgeMaxDB   = 8
	crunchMaxDB = 15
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

// gainClass maps harmonic richness to the cookbook's gain tags.
func gainClass(p audio.Profile) string {
	richness := p.Gain.HarmonicRichnessDB
	if !richness.Valid() {
		return "unknown"
	}
	switch {
	case richness.Value < cleanMaxDB:
		return "clean"
	case richness.Value < edgeMaxDB:
		return "edge"
	case richness.Value < crunchMaxDB:
		return "crunch"
	default:
		return "highgain"
	}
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
	return []Ingredient{{
		Kind:       kind,
		Tag:        gain,
		Reason:     fmt.Sprintf("harmonic richness %.1f dB", p.Gain.HarmonicRichnessDB.Value),
		Confidence: p.Gain.HarmonicRichnessDB.Confidence,
	}}
}

// effectIngredients names the drive family and the time-based effects the
// profile actually measured. The amp's gain class already covers the gain, so
// no separate drive block is named: the profile cannot tell a pedal's gain
// from the amp's.
func effectIngredients(p audio.Profile) []Ingredient {
	var ingredients []Ingredient

	if flatness := p.Gain.SpectralFlatness; flatness.Valid() && flatness.Value >= fuzzFlatness {
		ingredients = append(ingredients, fx("fuzz", fmt.Sprintf("spectral flatness %.2f", flatness.Value), flatness.Confidence))
	}

	if delay := p.FX.DelayMS; delay.Valid() {
		reason := fmt.Sprintf("%.0f ms between repeats", delay.Value)
		if feedback := p.FX.FeedbackDB; feedback.Valid() {
			reason += fmt.Sprintf(", %.0f dB per repeat", feedback.Value)
		}
		if mix := p.FX.WetMixDB; mix.Valid() {
			reason += fmt.Sprintf(", %.0f dB wet", mix.Value)
		}
		ingredients = append(ingredients, fx("delay", reason, delay.Confidence))
	}
	if tremolo := p.FX.TremoloRateHz; tremolo.Valid() {
		reason := fmt.Sprintf("%.1f Hz", tremolo.Value)
		if depth := p.FX.TremoloDepth; depth.Valid() {
			reason += fmt.Sprintf(", depth %.2f", depth.Value)
		}
		ingredients = append(ingredients, fx("tremolo", reason, tremolo.Confidence))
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
		return []Ingredient{fx("reverb", reason, reverb.Confidence)}
	}
	gap := p.FX.GapLevelDB
	if !gap.Valid() || gap.Value <= minGapLevelDB {
		return nil
	}
	reason := fmt.Sprintf("the gaps sit only %.1f dB below the notes, which a room or a delay would both do", -gap.Value)
	return []Ingredient{fx("reverb", reason, gap.Confidence)}
}

// fx is one effect ingredient.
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
