package audio

import (
	"math"
	"math/rand"
	"testing"
)

func TestEstimateStereoOnAMonoCopy(t *testing.T) {
	channel := sine(220, 1, testRate)
	correlation, width := EstimateStereo(Signal{SampleRate: testRate, Samples: channel, Left: channel, Right: channel})

	if math.Abs(correlation.Value-1) > 1e-6 {
		t.Fatalf("correlation = %.6f, want 1", correlation.Value)
	}
	if width.Value > -20 {
		t.Fatalf("width = %.1f dB, want far below 0 for identical channels", width.Value)
	}
}

func TestEstimateStereoOnIndependentNoise(t *testing.T) {
	left := make([]float64, testRate)
	right := make([]float64, testRate)
	leftSource := rand.New(rand.NewSource(1))
	rightSource := rand.New(rand.NewSource(2))
	for i := range left {
		left[i] = leftSource.Float64()*2 - 1
		right[i] = rightSource.Float64()*2 - 1
	}

	correlation, width := EstimateStereo(Signal{SampleRate: testRate, Samples: left, Left: left, Right: right})
	if math.Abs(correlation.Value) > 0.1 {
		t.Fatalf("correlation = %.2f, want about 0 for independent noise", correlation.Value)
	}
	if math.Abs(width.Value) > 2 {
		t.Fatalf("width = %.1f dB, want about 0 for independent equal-power channels", width.Value)
	}
}

func TestEstimateStereoNeedsTwoChannels(t *testing.T) {
	signal := signalAt(testRate, sine(220, 1, testRate))
	correlation, width := EstimateStereo(signal)
	if correlation.Valid() || width.Valid() {
		t.Fatalf("stereo = %+v, %+v, want unmeasured for a mono signal", correlation, width)
	}
}
