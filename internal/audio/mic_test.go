package audio

import (
	"context"
	"math"
	"math/rand"
	"testing"
)

func TestEstimateMicDistanceFindsADelayedCopy(t *testing.T) {
	const delaySeconds = 0.0005 // 0.5 ms two-way path -> 8.6 cm
	signal := signalAt(testRate, delayedNoise(testRate, delaySeconds, 0.5))
	spectrum, err := SpectrumOf(context.Background(), signal, 8192)
	if err != nil {
		t.Fatalf("spectrum: %v", err)
	}

	distance := EstimateMicDistance(spectrum)
	if !distance.Valid() {
		t.Fatal("a delayed copy must yield a mic distance")
	}
	want := soundSpeedMetersPerSec * delaySeconds / 2
	if math.Abs(distance.Value-want) > 0.02 {
		t.Fatalf("distance = %.3f m, want %.3f m within 2 cm", distance.Value, want)
	}
}

func TestEstimateMicDistanceIsSilentOnATone(t *testing.T) {
	spectrum := spectrumOf(t, signalAt(testRate, sine(440, 1, testRate)), 8192)
	if distance := EstimateMicDistance(spectrum); distance.Valid() {
		t.Fatalf("distance = %+v, want unmeasured for a single tone", distance)
	}
}

func TestEstimateMicDistanceNeedsASpectrum(t *testing.T) {
	if distance := EstimateMicDistance(Spectrum{}); distance.Valid() {
		t.Fatalf("distance = %+v, want unmeasured for an empty spectrum", distance)
	}
}

// delayedNoise is white noise plus a quieter copy delayed by delaySeconds.
func delayedNoise(sampleRate int, delaySeconds, gain float64) []float64 {
	source := rand.New(rand.NewSource(7))
	samples := make([]float64, sampleRate*2)
	for i := range samples {
		samples[i] = source.Float64()*2 - 1
	}

	out := make([]float64, len(samples))
	copy(out, samples)
	delay := int(delaySeconds * float64(sampleRate))
	for i := delay; i < len(samples); i++ {
		out[i] += gain * samples[i-delay]
	}
	normalize(out, 0.8)
	return out
}
