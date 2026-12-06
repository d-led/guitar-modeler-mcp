package audio

import "testing"

func TestAProfileComparedWithItselfIsTheSameTake(t *testing.T) {
	profile := Profile{
		Gain: Gain{HarmonicRichnessDB: Measured(7, 1)},
		Tone: Tone{OctaveBandsDB: [8]Measurement{Measured(-12, 1)}},
	}

	comparison := Compare(profile, profile)
	if !comparison.Same {
		t.Fatalf("a profile differs from itself: differing %v, unpaired %v", comparison.Differing, comparison.Unpaired)
	}
	if comparison.Compared == 0 {
		t.Fatal("nothing was compared")
	}
}

func TestALevelChangeIsReportedAsAlevelNotAsADifferentTake(t *testing.T) {
	quiet := Profile{
		Gain:     Gain{HarmonicRichnessDB: Measured(7, 1)},
		Loudness: Loudness{IntegratedLUFS: Measured(-20, 1), TruePeakDBTP: Measured(-8, 1)},
	}
	loud := quiet
	loud.Loudness.IntegratedLUFS = Measured(-14, 1)
	loud.Loudness.TruePeakDBTP = Measured(-2, 1)

	comparison := Compare(quiet, loud)
	if !comparison.Same {
		t.Fatalf("a gain change made the takes differ: %v", comparison.Differing)
	}
	if got := comparison.Level.IntegratedLUFS.Value; got != 6 {
		t.Fatalf("integrated level delta = %v LU, want 6", got)
	}
	if got := comparison.Level.TruePeakDBTP.Value; got != 6 {
		t.Fatalf("true peak delta = %v dB, want 6", got)
	}
}

func TestADifferentMeasurementIsNamed(t *testing.T) {
	a := Profile{Tone: Tone{OctaveBandsDB: [8]Measurement{Measured(-6, 1)}}}
	b := Profile{Tone: Tone{OctaveBandsDB: [8]Measurement{Measured(-4, 1)}}}

	comparison := Compare(a, b)
	if comparison.Same {
		t.Fatal("a two decibel move must not read as the same take")
	}
	if len(comparison.Differing) != 1 || comparison.Differing[0].Name != "tone.octave_band_63_hz_db" {
		t.Fatalf("differing = %v, want the 63 Hz band", comparison.Differing)
	}
	if got := comparison.Differing[0].Delta; got != 2 {
		t.Fatalf("delta = %v dB, want 2", got)
	}
}

func TestAFieldTheOtherSideCannotShowProvesNothing(t *testing.T) {
	a := Profile{Dynamics: Dynamics{DecayDBPerS: Measured(120, 1)}}
	b := Profile{}

	comparison := Compare(a, b)
	if comparison.Same {
		t.Fatal("a one-sided measurement must not read as the same take")
	}
	if len(comparison.Unpaired) != 1 || comparison.Unpaired[0] != "dynamics.decay_db_s" {
		t.Fatalf("unpaired = %v, want the decay rate", comparison.Unpaired)
	}
}

func TestFieldsNeitherSideMeasuredAreOutOfScope(t *testing.T) {
	profile := Profile{Gain: Gain{OddEvenDB: Measured(1, 1)}}

	comparison := Compare(profile, profile)
	if len(comparison.Unpaired) != 0 {
		t.Fatalf("unpaired = %v, want nothing for fields neither side measured", comparison.Unpaired)
	}
	if comparison.Compared != 1 {
		t.Fatalf("compared = %d, want only the measured entry", comparison.Compared)
	}
}

func TestAComparisonOfNothingProvesNothing(t *testing.T) {
	if Compare(Profile{}, Profile{}).Same {
		t.Fatal("two empty profiles must not read as the same take")
	}
}
