package audio

import (
	"math"
	"testing"
)

func TestEstimateTremoloFindsRateAndDepth(t *testing.T) {
	signal := signalAt(testRate, tremoloSignal(testRate, 220, 5, 0.5))
	rate, depth := EstimateTremolo(signal)

	if !rate.Valid() || !depth.Valid() {
		t.Fatalf("rate = %+v depth = %+v, want both measured", rate, depth)
	}
	if math.Abs(rate.Value-5) > 0.5 {
		t.Fatalf("rate = %.2f Hz, want 5 Hz within 0.5", rate.Value)
	}
	if depth.Value < 0.35 || depth.Value > 0.65 {
		t.Fatalf("depth = %.2f, want about 0.5", depth.Value)
	}
}

func TestEstimateTremoloIsSilentWithoutModulation(t *testing.T) {
	rate, depth := EstimateTremolo(signalAt(testRate, sine(220, 2, testRate)))
	if rate.Valid() || depth.Valid() {
		t.Fatalf("rate = %+v depth = %+v, want unmeasured for a steady note", rate, depth)
	}
}

// tremoloSignal is a tone amplitude-modulated at lfoHz.
func tremoloSignal(sampleRate int, hz, lfoHz, depth float64) []float64 {
	samples := make([]float64, sampleRate*3)
	for i := range samples {
		t := float64(i) / float64(sampleRate)
		level := 1 + depth*math.Sin(2*math.Pi*lfoHz*t)
		samples[i] = level * math.Sin(2*math.Pi*hz*t)
	}
	normalize(samples, 0.8)
	return samples
}
