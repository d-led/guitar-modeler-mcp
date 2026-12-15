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

func TestSilenceAroundANoteDoesNotLiftItsCrest(t *testing.T) {
	// A take that is one note and then four seconds of silence is the same tone
	// as the note itself: the silence does not make it a dynamic performance.
	note := sine(220, 1, testRate)
	padded := make([]float64, 4*testRate)
	copy(padded[testRate:], note)

	alone := EstimateCrestFactor(signalAt(testRate, note))
	inTake := EstimateCrestFactor(signalAt(testRate, padded))
	if math.Abs(inTake.Value-alone.Value) > 0.5 {
		t.Fatalf("crest = %.1f dB with silence around the note, %.1f dB for the note alone: "+
			"the rests must not count as the tone", inTake.Value, alone.Value)
	}
}
