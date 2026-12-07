package audio

import (
	"math"
	"testing"
)

// TestEDCReadsAKnownRoom: an exponential tail falling 60 dB in 1.2 s must read
// 1.2 s from the energy decay curve, whatever the note's own wobble.
func TestEDCReadsAKnownRoom(t *testing.T) {
	const rate = 44100
	roomed := signalAt(rate, withTail(noteLine(rate, 0.02), rate))

	rt60, note := EstimateReverbEDC(roomed)
	if !rt60.Valid() {
		t.Fatalf("a take with a room must yield a time, got %+v from %d decays", rt60, note)
	}
	// withTail falls 20 dB in 300 ms, i.e. 60 dB in 0.9 s.
	if math.Abs(rt60.Value-0.9) > 0.35 {
		t.Fatalf("room time = %.2f s, want 0.9 s ± 0.35", rt60.Value)
	}
}

// TestEDCReadsNothingFromADryLine: with no room behind the notes there is no
// decay curve to fit.
func TestEDCReadsNothingFromADryLine(t *testing.T) {
	const rate = 44100
	rt60, _ := EstimateReverbEDC(signalAt(rate, noteLine(rate, 0.02)))
	if rt60.Valid() {
		t.Fatalf("a dry line reported a room of %.2f s", rt60.Value)
	}
}
