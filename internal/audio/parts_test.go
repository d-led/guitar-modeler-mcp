package audio

import (
	"math"
	"testing"
)

func TestPartSplitSeesTwoLinesOnTheTwoChannels(t *testing.T) {
	// given one part per channel, a fourth apart
	s := stereoSignal(sine(220, 1, testRate), sine(293.66, 1, testRate))

	// when the channels are compared
	split := measurePartSplit(t, s)

	// then the distance is the interval between them
	if !split.Valid() {
		t.Fatal("two voiced channels must yield a split")
	}
	if math.Abs(split.Value-500) > 40 {
		t.Fatalf("split = %.0f cents, want about 500 for a perfect fourth", split.Value)
	}
}

func TestPartSplitIsSilentForOnePartOnBothChannels(t *testing.T) {
	// given the same performance on both channels, as a stereo effect leaves it
	s := stereoSignal(sine(220, 1, testRate), sine(220, 1, testRate))

	if split := measurePartSplit(t, s); split.Value > 30 {
		t.Fatalf("split = %.0f cents, want about 0 for one part", split.Value)
	}
}

func TestPartSplitIsSilentForAMonoSignal(t *testing.T) {
	if split := measurePartSplit(t, signalAt(testRate, sine(220, 1, testRate))); split.Valid() {
		t.Fatalf("split = %+v for a mono signal, want unmeasured", split)
	}
}

func TestTwoPartsAreNamedAsAnUncertainty(t *testing.T) {
	// given a profile whose channels carry different lines
	p := Profile{}
	p.Stereo.PartSplitCents = Measured(500, 0.9)

	// then the caller is told the recording is not one instrument
	if !contains(uncertaintyOf(p), "instrument.multi") {
		t.Fatalf("uncertain = %v, want instrument.multi", uncertaintyOf(p))
	}

	// and a single part raises nothing
	p.Stereo.PartSplitCents = Measured(20, 0.9)
	if contains(uncertaintyOf(p), "instrument.multi") {
		t.Fatalf("uncertain = %v, want no instrument.multi for one part", uncertaintyOf(p))
	}
}

// stereoSignal is a signal with the two channels kept apart.
func stereoSignal(left, right []float64) Signal {
	return Signal{SampleRate: testRate, Samples: left, Left: left, Right: right}
}

func measurePartSplit(t *testing.T, s Signal) Measurement {
	t.Helper()
	split, err := EstimatePartSplit(t.Context(), s, DefaultPitchConfig)
	if err != nil {
		t.Fatalf("EstimatePartSplit: %v", err)
	}
	return split
}

func uncertaintyOf(p Profile) []string { return uncertainOf(p) }
