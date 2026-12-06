package audio

import (
	"math"
	"testing"
)

func TestDescribeFindsTheStopsInAPerformance(t *testing.T) {
	// given a phrase, a 200 ms gap, then another phrase
	samples := make([]float64, 3*testRate/2)
	addScaled(samples, harmonicTone(220, 0.4, testRate, func(h int) float64 { return 1 / float64(h) }), 0, 1)
	addScaled(samples, harmonicTone(220, 0.4, testRate, func(h int) float64 { return 1 / float64(h) }), int(0.6*testRate), 1)

	d := Describe(signalAt(testRate, samples))

	// the gap between the phrases, and the silence the buffer ends with
	if len(d.Stops) != 2 {
		t.Fatalf("stops = %+v, want the gap and the trailing silence", d.Stops)
	}
	if math.Abs(d.Stops[0].AtSeconds-0.4) > 0.03 {
		t.Errorf("stop at %.2f s, want about 0.40", d.Stops[0].AtSeconds)
	}
	if math.Abs(d.Stops[0].LengthMS-200) > 40 {
		t.Errorf("stop length %.0f ms, want about 200", d.Stops[0].LengthMS)
	}
	if d.Stops[1].AtSeconds < 1.0 {
		t.Errorf("second stop at %.2f s, want the trailing silence after 1.0 s", d.Stops[1].AtSeconds)
	}
}

func TestDescribeReportsTheRepeatRateOfTheEnvelope(t *testing.T) {
	// given four notes 300 ms apart
	d := Describe(signalAt(testRate, repeatingBursts(testRate, 0.3, 1, 0.7, 0.5, 0.35)))

	if len(d.RepeatPeaks) == 0 {
		t.Fatal("a repeating envelope must show a lag")
	}
	if math.Abs(d.RepeatPeaks[0].LagMS-300) > 30 {
		t.Fatalf("strongest lag = %.0f ms, want about 300", d.RepeatPeaks[0].LagMS)
	}
	if d.RepeatPeaks[0].Strength <= 0 || d.RepeatPeaks[0].Strength > 1 {
		t.Fatalf("strength = %.2f, want a normalised correlation", d.RepeatPeaks[0].Strength)
	}
}

func TestDescribeKeepsTheTimelineShortEnoughToRead(t *testing.T) {
	d := Describe(signalAt(testRate, sine(220, 2, testRate)))

	if len(d.Timeline) < 15 || len(d.Timeline) > 25 {
		t.Fatalf("timeline has %d points for 2 s, want about 20 at 100 ms", len(d.Timeline))
	}
	if d.Timeline[0].LevelDB > 0.5 || d.Timeline[0].LevelDB < -3 {
		t.Fatalf("first level %.1f dB, want the signal's own level near 0 dB", d.Timeline[0].LevelDB)
	}
}

func TestDescribeIsQuietOnSilence(t *testing.T) {
	d := Describe(signalAt(testRate, make([]float64, testRate)))

	if len(d.Timeline) != 0 || len(d.Stops) != 0 || len(d.RepeatPeaks) != 0 {
		t.Fatalf("describe on silence = %+v, want an empty map", d)
	}
}
