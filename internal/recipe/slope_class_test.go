package recipe

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
)

// TestWhetherATakeIsDrivenIsDecidedByTheSlopeOrTheCrest: on real pedals the sum
// of harmonics does not separate a clean guitar from a distortion (both are
// dominated by their first five harmonics), while the slope the harmonics fall
// at, together with the crest, does. Measured on the EGFxSet corpus: a clean
// Stratocaster slopes about -21 dB per octave with a 7.7 dB crest, a tube
// screamer -13 with 6.3, and a RAT2 at distortion full -10 with 3.3.
func TestWhetherATakeIsDrivenIsDecidedByTheSlopeOrTheCrest(t *testing.T) {
	for _, tc := range []struct {
		name       string
		slopeDBOct float64
		crestDB    float64
		want       string
	}{
		{"a clean note", -24.3, 7.7, "clean"},
		// A dull note whose peaks are intact is still clean: a low note on the
		// neck pickup measures this, and calling it driven drafts a crunch amp.
		{"a dull note with its transients", -18, 7.7, "clean"},
		{"a dark pedal that kept its peaks", -18, 3, "edge"},
		{"a tube screamer", -14, 6.3, "crunch"},
		{"a distortion", -10, 3.3, "highgain"},
	} {
		if got := fromProfile(sloped(tc.slopeDBOct, tc.crestDB)); got != tc.want {
			t.Errorf("%s (%.1f dB/oct, %.1f dB crest) reads %q, want %q",
				tc.name, tc.slopeDBOct, tc.crestDB, got, tc.want)
		}
	}
}

// TestTheSlopeOutranksTheSum: the corpus measures the same sum for both ends of
// the pedal range, so a take whose slope is measured must not be classed by its
// richness alone.
func TestTheSlopeOutranksTheSum(t *testing.T) {
	riding := audio.Profile{Gain: audio.Gain{
		HarmonicRichnessDB: audio.Measured(0, 1),
		HarmonicSlopeDBOct: audio.Measured(-10, 1),
		CrestFactorDB:      audio.Measured(5, 1),
	}}
	if got := fromProfile(riding); got != "highgain" {
		t.Fatalf("0 dB of richness at -10 dB/oct reads as %q, want high gain", got)
	}
}

// sloped is a take whose harmonic slope and crest were measured.
func sloped(slopeDBOct, crestDB float64) audio.Profile {
	return audio.Profile{Gain: audio.Gain{
		HarmonicSlopeDBOct: audio.Measured(slopeDBOct, 1),
		CrestFactorDB:      audio.Measured(crestDB, 1),
	}}
}
