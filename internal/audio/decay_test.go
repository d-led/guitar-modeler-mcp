package audio

import (
	"math"
	"testing"
)

func TestEstimateDecayFollowsAnExponentialStringDecay(t *testing.T) {
	decay := EstimateDecay(signalAt(testRate, decayingSignal(testRate, 0.3)))

	if !decay.Valid() {
		t.Fatal("a plucked note that fades must yield a decay rate")
	}
	// e^(-t/0.3) falls 8.686 dB per time constant, so about 29 dB/s.
	want := 8.686 / 0.3
	if math.Abs(decay.Value-want) > 4 {
		t.Fatalf("decay = %.1f dB/s, want %.1f dB/s within 4", decay.Value, want)
	}
	if decay.Value <= 0 {
		t.Fatalf("decay = %.1f dB/s, want a positive rate of level loss", decay.Value)
	}
}

func TestEstimateDecayReadsAFasterDecayAsALargerRate(t *testing.T) {
	slow := EstimateDecay(signalAt(testRate, decayingSignal(testRate, 0.4)))
	fast := EstimateDecay(signalAt(testRate, decayingSignal(testRate, 0.1)))

	if !slow.Valid() || !fast.Valid() {
		t.Fatalf("slow = %+v fast = %+v, want both measured", slow, fast)
	}
	if fast.Value <= slow.Value {
		t.Fatalf("fast decay = %.1f dB/s, slow decay = %.1f dB/s, want the fast decay larger", fast.Value, slow.Value)
	}
}

func TestEstimateDecayIsSilentOnASustainedNote(t *testing.T) {
	decay := EstimateDecay(signalAt(testRate, sine(220, 1, testRate)))
	if decay.Valid() {
		t.Fatalf("decay = %+v, want unmeasured for a note held at one level", decay)
	}
}

func TestEstimateDecayIsSilentOnSilence(t *testing.T) {
	decay := EstimateDecay(signalAt(testRate, make([]float64, testRate/2)))
	if decay.Valid() {
		t.Fatalf("decay = %+v, want unmeasured without a note", decay)
	}
}

func TestEstimateDecayIgnoresTheReverbTailAfterANoteOff(t *testing.T) {
	// The dry note is held flat and stops dead; only the room decays.
	decay := EstimateDecay(signalAt(testRate, reverbSignal(testRate, 0.15)))
	if decay.Valid() {
		t.Fatalf("decay = %+v, want unmeasured: the string did not decay, the room did", decay)
	}
}

func TestEstimateDecayNeedsANoteThatFalls(t *testing.T) {
	decay := EstimateDecay(signalAt(testRate, sine(220, 0.02, testRate)))
	if decay.Valid() {
		t.Fatalf("decay = %+v, want unmeasured for a 20 ms note", decay)
	}
}
