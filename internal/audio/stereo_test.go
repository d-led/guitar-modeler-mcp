package audio

import (
	"context"
	"math"
	"math/rand"
	"testing"
)

func TestEstimateStereoOnAMonoCopy(t *testing.T) {
	channel := sine(220, 1, testRate)
	stereo, err := EstimateStereo(context.Background(), Signal{SampleRate: testRate, Samples: channel, Left: channel, Right: channel}, DefaultSpectrumFrame)
	if err != nil {
		t.Fatalf("stereo: %v", err)
	}

	if math.Abs(stereo.Correlation.Value-1) > 1e-6 {
		t.Fatalf("correlation = %.6f, want 1", stereo.Correlation.Value)
	}
	if stereo.WidthDB.Value > -20 {
		t.Fatalf("width = %.1f dB, want far below 0 for identical channels", stereo.WidthDB.Value)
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

	correlation, width := stereoCorrelation(Signal{SampleRate: testRate, Samples: left, Left: left, Right: right})
	if math.Abs(correlation.Value) > 0.1 {
		t.Fatalf("correlation = %.2f, want about 0 for independent noise", correlation.Value)
	}
	if math.Abs(width.Value) > 2 {
		t.Fatalf("width = %.1f dB, want about 0 for independent equal-power channels", width.Value)
	}
}

func TestEstimateStereoNeedsTwoChannels(t *testing.T) {
	signal := signalAt(testRate, sine(220, 1, testRate))
	stereo, err := EstimateStereo(context.Background(), signal, DefaultSpectrumFrame)
	if err != nil {
		t.Fatalf("stereo: %v", err)
	}
	if stereo.Correlation.Valid() || stereo.WidthDB.Valid() {
		t.Fatalf("stereo = %+v, want unmeasured for a mono signal", stereo)
	}
}

func TestStereoBandWidthsLocaliseWideContent(t *testing.T) {
	left := sine(80, 1, testRate)
	right := sine(80, 1, testRate)
	for i := range left {
		phase := 2 * math.Pi * 4000 * float64(i) / float64(testRate)
		left[i] += 0.5 * math.Sin(phase)
		right[i] += 0.5 * math.Cos(phase) // quadrature: uncorrelated at 4 kHz
	}

	stereo, err := EstimateStereo(context.Background(), Signal{SampleRate: testRate, Samples: left, Left: left, Right: right}, DefaultSpectrumFrame)
	if err != nil {
		t.Fatalf("stereo: %v", err)
	}
	if stereo.LowWidthDB.Value > -20 {
		t.Fatalf("low width = %.1f dB, want a centred 80 Hz note", stereo.LowWidthDB.Value)
	}
	if math.Abs(stereo.HighWidthDB.Value) > 2 {
		t.Fatalf("high width = %.1f dB, want wide 4 kHz content", stereo.HighWidthDB.Value)
	}
}
