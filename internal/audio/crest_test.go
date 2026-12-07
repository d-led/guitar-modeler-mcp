package audio

import (
	"math"
	"testing"
)

// TestCrestFallsAsTheSignalIsClipped: a sine's crest is 3 dB; a clean pick is
// far above it; clipping squashes the peak back toward the RMS.
func TestCrestFallsAsTheSignalIsClipped(t *testing.T) {
	const rate = 44100
	pure := EstimateCrestFactor(signalAt(rate, sine(220, 1, rate)))
	if !pure.Valid() || math.Abs(pure.Value-3.01) > 0.1 {
		t.Fatalf("a sine's crest = %.2f dB, want 3.0", pure.Value)
	}

	clipped := make([]float64, len(sine(220, 1, rate)))
	for i, v := range sine(220, 1, rate) {
		clipped[i] = math.Max(-0.5, math.Min(0.5, 2*v))
	}
	squashed := EstimateCrestFactor(signalAt(rate, clipped))
	if squashed.Value >= pure.Value {
		t.Fatalf("a clipped sine's crest (%.2f dB) must sit below the sine's (%.2f dB)", squashed.Value, pure.Value)
	}
}
