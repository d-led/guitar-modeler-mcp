package audio

import "testing"

func TestPickupPositionNeedsAConfidentFit(t *testing.T) {
	// A smooth 1/n envelope has no null, so no position can be claimed.
	smooth := make([]float64, maxHarmonic)
	for h := range smooth {
		smooth[h] = 1 / float64(h+1)
	}

	pickup := pickupFromEnvelope(harmonicEnvelope{Amplitudes: smooth})
	if pickup.Position != PositionUnknown {
		t.Fatalf("position = %q (ratio %.3f), want unknown without a comb", pickup.Position, pickup.Ratio.Value)
	}
}

func TestPickupPositionIsNamedForAConfidentComb(t *testing.T) {
	pickup := pickupFromEnvelope(harmonicEnvelope{Amplitudes: combEnvelope(0.239)})
	if pickup.Position != PositionNeck {
		t.Fatalf("position = %q (ratio %.3f), want neck", pickup.Position, pickup.Ratio.Value)
	}
}

func TestPickupRatioOnTheGridEdgeIsNotTrusted(t *testing.T) {
	edge := combEnvelope(identifiabilityRatio / maxHarmonic)
	fit, ok := fitPickupRatio(edge)
	if !ok {
		t.Fatal("a comb at the grid edge must still be fitted")
	}
	if fit.Confidence != 0 {
		t.Fatalf("confidence = %.2f, want 0 for a solution without an observed null", fit.Confidence)
	}
}
