package audio

import "testing"

func TestEstimateSustainNeedsSignalAfterTheOnset(t *testing.T) {
	short := signalAt(testRate, sine(220, 0.3, testRate))
	if got := EstimateSustain(short); got.Valid() {
		t.Fatalf("sustain = %+v, want unmeasured for a 300 ms signal", got)
	}
}

func TestEstimateSustainIsSilentOnSilence(t *testing.T) {
	silence := signalAt(testRate, make([]float64, testRate))
	if got := EstimateSustain(silence); got.Valid() {
		t.Fatalf("sustain = %+v, want unmeasured on silence", got)
	}
}
