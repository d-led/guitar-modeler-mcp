package audio

import "testing"

func TestFirstDipPrefersTheFirstQualifyingDip(t *testing.T) {
	normalised := []float64{1, 1, 1, 1, 1, 0.1, 1, 1, 1, 1}
	if got := firstDip(normalised, 2, 9); got != 5 {
		t.Fatalf("firstDip = %d, want 5", got)
	}
}

func TestFirstDipFallsBackToTheGlobalMinimum(t *testing.T) {
	normalised := make([]float64, 10)
	for i := range normalised {
		normalised[i] = 0.5
	}
	normalised[4] = 0.3 // local minimum, above the absolute threshold

	if got := firstDip(normalised, 2, 9); got != 4 {
		t.Fatalf("firstDip = %d, want the global minimum at 4", got)
	}
}

func TestFirstDipRejectsAnAperiodicFrame(t *testing.T) {
	normalised := make([]float64, 10)
	for i := range normalised {
		normalised[i] = 0.5
	}
	if got := firstDip(normalised, 2, 9); got != -1 {
		t.Fatalf("firstDip = %d, want -1 for an aperiodic frame", got)
	}
}
