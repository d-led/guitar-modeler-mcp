package audio

import (
	"math"
	"testing"
)

// How wide a recording is decides whether reading the side channel can isolate
// a part, so describe reports it before an analysis is spent.
func TestDescribeSaysHowWideTheRecordingIs(t *testing.T) {
	tone := sine(220, 0.5, 44100)

	// given a tone both sides play, and two different tones, one per side
	centred := Describe(stereoSignal(tone, tone))
	wide := Describe(stereoSignal(tone, sine(330, 0.5, 44100)))

	// then the centred one has no side content and the split one is all side
	if !centred.SideToMidDB.Valid() || !wide.SideToMidDB.Valid() {
		t.Fatal("a stereo recording reported no width")
	}
	if centred.SideToMidDB.Value > -40 {
		t.Fatalf("centred width = %.1f dB, want everything in the middle", centred.SideToMidDB.Value)
	}
	if math.Abs(wide.SideToMidDB.Value) > 1 {
		t.Fatalf("split width = %.1f dB, want about 0 for two independent parts", wide.SideToMidDB.Value)
	}
	if centred.Correlation.Value < 0.99 {
		t.Fatalf("centred correlation = %.2f, want 1", centred.Correlation.Value)
	}
	if math.Abs(wide.Correlation.Value) > 0.01 {
		t.Fatalf("split correlation = %.2f, want 0 between two independent parts", wide.Correlation.Value)
	}
}

func TestDescribeAMonoRecordingHasNoWidth(t *testing.T) {
	described := Describe(signalAt(44100, sine(220, 0.5, 44100)))
	if described.SideToMidDB.Valid() || described.Correlation.Valid() {
		t.Fatalf("a mono recording reported stereo numbers: %+v", described)
	}
}
