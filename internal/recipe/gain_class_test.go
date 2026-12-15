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

// TestAnAmpTakeIsClassedByItsCrest: a cabinet rolls the harmonics off, so a
// THR-II CRUNCH CLASSIC measured -19.5 dB/oct at drive 20 and -21.7 dB/oct at
// drive 100 - both past the DI crunch line - while its crest factor walked with
// the drive: 24.2 dB at 20, 14.3 at 60, 12.8 at 80, 9.3 at 100. The ladder on
// the bridge humbucker read 25.0, 15.3 and 9.1 - the same bands.
func TestAnAmpTakeIsClassedByItsCrest(t *testing.T) {
	cases := []struct {
		name  string
		crest float64
		want  string
	}{
		{"the clean amp", 24.1, "clean"},
		{"the clean amp on the bridge humbucker", 25.0, "clean"},
		{"the crunch amp at drive 20", 24.2, "clean"},
		{"the crunch amp at drive 60", 14.3, "crunch"},
		{"the crunch amp at drive 80", 12.8, "crunch"},
		{"the crunch amp on the bridge humbucker", 15.3, "crunch"},
		{"the crunch amp at drive 100", 9.3, "highgain"},
		{"the high-gain amp", 10.2, "highgain"},
		{"the high-gain amp on the bridge humbucker", 9.1, "highgain"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			take := ampTake(-21.7, c.crest)
			if gain := fromProfile(take); gain != c.want {
				t.Errorf("a %.1f dB crest reads as %q, want %q", c.crest, gain, c.want)
			}
		})
	}
}

// TestTheCabinetMovesTheSlopeNotTheClass: at CRUNCH CLASSIC drive 60 the
// American 2x12 measured -21.9 dB/oct and the bypassed cabinet -16.5 dB/oct,
// the crest at 14.9 against 15.5. The slope moved with the cabinet; the class
// is the same crunch preset on both takes.
func TestTheCabinetMovesTheSlopeNotTheClass(t *testing.T) {
	cases := []struct {
		cab  string
		take audio.Profile
	}{
		{"the American 2x12", ampTake(-21.9, 14.9)},
		{"its cabinet bypassed", ampTake(-16.5, 15.5)},
	}
	for _, c := range cases {
		if gain := fromProfile(c.take); gain != "crunch" {
			t.Errorf("CRUNCH CLASSIC at drive 60 with %s reads %q, want crunch", c.cab, gain)
		}
	}
}

// TestTheCaptureKindDecidesWhichMeasureRules: the same crest that reads crunch
// on an amp take is still read off the slope on a DI take, because a DI clip
// has no cabinet between the pickup and the converter.
func TestTheCaptureKindDecidesWhichMeasureRules(t *testing.T) {
	di := ampTake(-24, 14.3)
	di.Provenance.Input = audio.InputDI
	if gain := fromProfile(di); gain != "clean" {
		t.Errorf("the same numbers as a DI take read %q, want clean (the slope's answer)", gain)
	}
	amp := ampTake(-24, 14.3)
	amp.Provenance.Input = audio.InputAmp
	if gain := fromProfile(amp); gain != "crunch" {
		t.Errorf("as an amp take read %q, want crunch (the crest's answer)", gain)
	}
}

// TestAnAmpTakeWithoutACrestFallsBackToTheSlope: an older profile has no crest
// factor, so the DI rule answers rather than nothing.
func TestAnAmpTakeWithoutACrestFallsBackToTheSlope(t *testing.T) {
	take := ampTake(-8, 0)
	take.Gain.CrestFactorDB = audio.Measurement{}
	if gain := fromProfile(take); gain != "highgain" {
		t.Errorf("an amp take with no crest reads %q, want the slope's high gain", gain)
	}
}

// profile is a take with the two gain measurements filled in.
func profile(richnessDB, crestDB float64) audio.Profile {
	return audio.Profile{Gain: audio.Gain{
		HarmonicRichnessDB: audio.Measured(richnessDB, 1),
		CrestFactorDB:      audio.Measured(crestDB, 1),
	}}
}

// ampTake is an amp-captured take with its slope and crest filled in.
func ampTake(slopeDBOct, crestDB float64) audio.Profile {
	return audio.Profile{
		Provenance: audio.Provenance{Input: audio.InputAmp},
		Gain: audio.Gain{
			HarmonicSlopeDBOct: audio.Measured(slopeDBOct, 1),
			CrestFactorDB:      audio.Measured(crestDB, 1),
		},
	}
}

// fromProfile is the gain class FromProfile settles on.
func fromProfile(p audio.Profile) string {
	return FromProfile(p).GainClass
}
