package recipe

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
)

func TestHighGainToneNamesItsEffects(t *testing.T) {
	profile := audio.Profile{
		Instrument: audio.Instrument{Class: "guitar"},
		Gain: audio.Gain{
			HarmonicRichnessDB: audio.Measured(20, 1),
			SpectralFlatness:   audio.Measured(0.2, 1),
		},
		FX: audio.FX{
			DelayMS:     audio.Measured(380, 1),
			FeedbackDB:  audio.Measured(-6, 1),
			ReverbRT60S: audio.Measured(1.2, 1),
		},
	}

	r := FromProfile(profile)
	if r.GainClass != "highgain" {
		t.Fatalf("gain class = %q, want highgain", r.GainClass)
	}
	for _, want := range []string{"highgain", "fuzz", "delay", "reverb"} {
		if !hasTag(r, want) {
			t.Fatalf("tags = %v, want %q", tags(r), want)
		}
	}
	if hasTag(r, "drive") {
		t.Fatalf("tags = %v, must not add a drive block to a driven amp", tags(r))
	}
	if ing := ingredient(r, "delay"); ing.Reason == "" || ing.Confidence <= 0 {
		t.Fatalf("delay ingredient = %+v, want a cited reason and confidence", ing)
	}
}

func TestAnEffectCarriesTheNumbersBehindIt(t *testing.T) {
	r := FromProfile(audio.Profile{
		Instrument: audio.Instrument{Class: "guitar"},
		Gain:       audio.Gain{HarmonicRichnessDB: audio.Measured(20, 1)},
		FX: audio.FX{
			DelayMS:       audio.Measured(380, 1),
			FeedbackDB:    audio.Measured(-6, 1),
			WetMixDB:      audio.Measured(-9, 1),
			ReverbRT60S:   audio.Measured(1.2, 1),
			DampingRatio:  audio.Measured(0.7, 1),
			TremoloRateHz: audio.Measured(5, 1),
			TremoloDepth:  audio.Measured(0.6, 1),
		},
	})

	delay := ingredient(r, "delay")
	wantEqFloat(t, "delay time", delay.Params[ParamTimeMS], 380)
	wantEqFloat(t, "delay feedback", delay.Params[ParamFeedbackDB], -6)
	wantEqFloat(t, "delay wet", delay.Params[ParamWetDB], -9)

	reverb := ingredient(r, "reverb")
	wantEqFloat(t, "reverb rt60", reverb.Params[ParamRT60S], 1.2)
	wantEqFloat(t, "reverb damping", reverb.Params[ParamDamping], 0.7)

	tremolo := ingredient(r, "tremolo")
	wantEqFloat(t, "tremolo rate", tremolo.Params[ParamRateHz], 5)
	wantEqFloat(t, "tremolo depth", tremolo.Params[ParamDepth], 0.6)
}

func TestAnEffectNeverInventsAParameterItDidNotMeasure(t *testing.T) {
	// The ripple reads a delay's spacing and never its repeat level.
	r := FromProfile(audio.Profile{
		Instrument: audio.Instrument{Class: "guitar"},
		Gain:       audio.Gain{HarmonicRichnessDB: audio.Measured(20, 1)},
		FX:         audio.FX{DelayMS: audio.Measured(120, 1)},
	})

	delay := ingredient(r, "delay")
	if _, invented := delay.Params[ParamFeedbackDB]; invented {
		t.Fatalf("params = %v, want no feedback the profile never measured", delay.Params)
	}
	if _, invented := delay.Params[ParamWetDB]; invented {
		t.Fatalf("params = %v, want no wet level the profile never measured", delay.Params)
	}
	wantEqFloat(t, "delay time", delay.Params[ParamTimeMS], 120)
}

func TestEveryParameterDeclaresItsUnit(t *testing.T) {
	units := ParamUnits()
	for _, name := range ParamNames() {
		if units[name] == "" {
			t.Fatalf("parameter %q has no unit, so a consumer cannot tell whether a device knob takes it", name)
		}
	}
	if len(units) != len(ParamNames()) {
		t.Fatalf("units cover %d names, the vocabulary has %d", len(units), len(ParamNames()))
	}
}

func TestEveryParameterComesFromThePublishedVocabulary(t *testing.T) {
	known := map[string]bool{}
	for _, name := range ParamNames() {
		known[name] = true
	}
	profiles := []audio.Profile{
		{
			Instrument: audio.Instrument{Class: "guitar"},
			Gain:       audio.Gain{HarmonicRichnessDB: audio.Measured(20, 1), SpectralFlatness: audio.Measured(0.3, 1)},
			FX: audio.FX{
				DelayMS: audio.Measured(380, 1), FeedbackDB: audio.Measured(-6, 1), WetMixDB: audio.Measured(-9, 1),
				ReverbRT60S: audio.Measured(1.2, 1), DampingRatio: audio.Measured(0.7, 1),
				TremoloRateHz: audio.Measured(5, 1), TremoloDepth: audio.Measured(0.6, 1),
			},
		},
	}
	for _, profile := range profiles {
		for _, ingredient := range FromProfile(profile).Ingredients {
			for name := range ingredient.Params {
				if !known[name] {
					t.Fatalf("%s carries the unpublished parameter %q: a consumer cannot know what it means",
						ingredient.Tag, name)
				}
			}
		}
	}
}

func TestCleanToneHasNoDrive(t *testing.T) {
	r := FromProfile(audio.Profile{
		Instrument: audio.Instrument{Class: "guitar"},
		Gain: audio.Gain{
			HarmonicRichnessDB: audio.Measured(1.5, 1),
			SpectralFlatness:   audio.Measured(0.01, 1),
		},
	})

	if r.GainClass != "clean" {
		t.Fatalf("gain class = %q, want clean", r.GainClass)
	}
	for _, unwanted := range []string{"drive", "fuzz", "delay", "reverb"} {
		if hasTag(r, unwanted) {
			t.Fatalf("tags = %v, must not include %q", tags(r), unwanted)
		}
	}
}

func TestAFallTooShortToBeARoomNamesNoReverb(t *testing.T) {
	r := FromProfile(audio.Profile{
		Instrument: audio.Instrument{Class: "guitar"},
		Gain:       audio.Gain{HarmonicRichnessDB: audio.Measured(1, 1)},
		FX:         audio.FX{ReverbRT60S: audio.Measured(0.18, 0.9)},
	})

	if hasTag(r, "reverb") {
		t.Fatalf("tags = %v, must not name a room for a fall of 0.18 s: that is the note stopping",
			tags(r))
	}
}

func TestAGatedLoopWithSilentGapsIsNoRoom(t *testing.T) {
	r := FromProfile(audio.Profile{
		Instrument: audio.Instrument{Class: "guitar"},
		Gain:       audio.Gain{HarmonicRichnessDB: audio.Measured(1, 1)},
		FX:         audio.FX{ReverbRT60S: audio.Measured(0.18, 0.9), GapLevelDB: audio.Measured(-59.6, 1)},
	})

	if hasTag(r, "reverb") {
		t.Fatalf("tags = %v, must not name a room over gaps 60 dB down", tags(r))
	}
}

func TestFilledGapsNameARoomWithoutADecayTime(t *testing.T) {
	r := FromProfile(audio.Profile{
		Instrument: audio.Instrument{Class: "guitar"},
		Gain:       audio.Gain{HarmonicRichnessDB: audio.Measured(20, 1)},
		FX:         audio.FX{GapLevelDB: audio.Measured(-4, 1)},
	})

	room := ingredient(r, "reverb")
	if room.Reason == "" {
		t.Fatalf("tags = %v, want a reverb named from the filled gaps", tags(r))
	}
	if !strings.Contains(room.Reason, "4.0 dB") {
		t.Fatalf("reason = %q, want the gap level cited", room.Reason)
	}
}

func TestAQuietGapIsNoRoom(t *testing.T) {
	r := FromProfile(audio.Profile{
		Instrument: audio.Instrument{Class: "guitar"},
		Gain:       audio.Gain{HarmonicRichnessDB: audio.Measured(20, 1)},
		FX:         audio.FX{GapLevelDB: audio.Measured(-18, 1)},
	})

	if hasTag(r, "reverb") {
		t.Fatalf("tags = %v, must not name a room over gaps 18 dB down", tags(r))
	}
}

func TestBassUsesABassAmp(t *testing.T) {
	r := FromProfile(audio.Profile{
		Instrument: audio.Instrument{Class: "bass"},
		Gain:       audio.Gain{HarmonicRichnessDB: audio.Measured(5, 1)},
	})

	amp := ingredient(r, "edge")
	if amp.Kind != cookbook.KindBassAmp {
		t.Fatalf("amp kind = %q, want %q", amp.Kind, cookbook.KindBassAmp)
	}
}

func TestUnmeasuredGainIsUncertain(t *testing.T) {
	r := FromProfile(audio.Profile{Instrument: audio.Instrument{Class: "guitar"}})

	if r.GainClass != "unknown" {
		t.Fatalf("gain class = %q, want unknown", r.GainClass)
	}
	if len(r.Ingredients) != 0 {
		t.Fatalf("ingredients = %v, want none without a gain measurement", r.Ingredients)
	}
	if !contains(r.Uncertain, "gain") {
		t.Fatalf("uncertain = %v, want gain", r.Uncertain)
	}
}

func TestPickupBecomesAPlayingInstruction(t *testing.T) {
	r := FromProfile(audio.Profile{
		Instrument: audio.Instrument{Class: "guitar"},
		Pickup:     audio.Pickup{Position: audio.PositionNeck},
		Gain:       audio.Gain{HarmonicRichnessDB: audio.Measured(10, 1)},
	})

	if r.Playing != "play on the neck pickup" {
		t.Fatalf("playing = %q, want the neck instruction", r.Playing)
	}
}

// hasTag reports whether the recipe carries an ingredient with the tag.
func hasTag(r Recipe, tag string) bool {
	for _, ing := range r.Ingredients {
		if ing.Tag == tag {
			return true
		}
	}
	return false
}

// ingredient returns the first ingredient with the tag, or zero.
func ingredient(r Recipe, tag string) Ingredient {
	for _, ing := range r.Ingredients {
		if ing.Tag == tag {
			return ing
		}
	}
	return Ingredient{}
}

// tags lists the ingredient tags for a failure message.
func tags(r Recipe) []string {
	out := make([]string, len(r.Ingredients))
	for i, ing := range r.Ingredients {
		out[i] = ing.Tag
	}
	return out
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

// wantEqFloat asserts a parameter the recipe published.
func wantEqFloat(t *testing.T, what string, got, want float64) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %v, want %v", what, got, want)
	}
}
