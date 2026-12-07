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
