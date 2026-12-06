package audio

import "testing"

func TestEstimateAttackRejectsASlowSwell(t *testing.T) {
	samples := sine(440, 2, testRate)
	for i := range samples {
		samples[i] *= float64(i) / float64(len(samples))
	}

	if attack := EstimateAttack(signalAt(testRate, samples)); attack.Valid() {
		t.Fatalf("attack = %+v, want unmeasured for a two-second swell", attack)
	}
}
