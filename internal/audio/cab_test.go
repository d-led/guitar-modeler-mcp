package audio

import (
	"context"
	"math"
	"testing"
)

func TestEstimateCabCutoffsOnABandLimitedTone(t *testing.T) {
	const f0 = 50.0
	signal := make([]float64, 44100*2)
	for h := 1; h <= 100; h++ {
		frequency := f0 * float64(h)
		if frequency > 5000 {
			break
		}
		for i := range signal {
			signal[i] += math.Sin(2*math.Pi*frequency*float64(i)/44100) / float64(h)
		}
	}
	spectrum, err := SpectrumOf(context.Background(), signalAt(44100, signal), 8192)
	if err != nil {
		t.Fatalf("spectrum: %v", err)
	}
	low, high := EstimateCabCutoffs(spectrum)

	if !low.Valid() || !high.Valid() {
		t.Fatalf("cutoffs = %+v, %+v, want both measured", low, high)
	}
	if low.Value > 100 {
		t.Fatalf("low cutoff = %.1f Hz, want at most 100 Hz", low.Value)
	}
	if high.Value < 3000 || high.Value > 7000 {
		t.Fatalf("high cutoff = %.1f Hz, want between 3000 and 7000 Hz", high.Value)
	}
}

func TestEstimateCabCutoffsNeedsASpectrum(t *testing.T) {
	low, high := EstimateCabCutoffs(Spectrum{})
	if low.Valid() || high.Valid() {
		t.Fatalf("cutoffs = %+v, %+v, want unmeasured", low, high)
	}
}
