package recipe

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
)

// TestATakeThatKeepsItsTransientsIsNotHighGain: a plucked clean note carries a
// lot of energy above its fundamental, so the harmonic content alone reads like
// a driven amp. The crest factor is what separates them: distortion lifts the RMS
// towards the peaks and the crest falls.
func TestATakeThatKeepsItsTransientsIsNotHighGain(t *testing.T) {
	plucked := profile(24.8, 14.9)
	if gain := fromProfile(plucked); gain != "edge" {
		t.Errorf("a take with a 14.9 dB crest reads as %q, want edge", gain)
	}

	squashed := profile(24.8, 5)
	if gain := fromProfile(squashed); gain != "highgain" {
		t.Errorf("a take with a 5 dB crest reads as %q, want high gain", gain)
	}
}

// TestTheHarmonicsDecideWhenNoCrestWasMeasured: an older profile has no crest
// factor, and the rule it was built with still holds.
func TestTheHarmonicsDecideWhenNoCrestWasMeasured(t *testing.T) {
	onlyRichness := audio.Profile{Gain: audio.Gain{HarmonicRichnessDB: audio.Measured(20, 1)}}
	if gain := fromProfile(onlyRichness); gain != "highgain" {
		t.Errorf("20 dB of richness reads as %q, want high gain", gain)
	}
}

// profile is a take with the two gain measurements filled in.
func profile(richnessDB, crestDB float64) audio.Profile {
	return audio.Profile{Gain: audio.Gain{
		HarmonicRichnessDB: audio.Measured(richnessDB, 1),
		CrestFactorDB:      audio.Measured(crestDB, 1),
	}}
}

// fromProfile is the gain class FromProfile settles on.
func fromProfile(p audio.Profile) string {
	return FromProfile(p).GainClass
}
