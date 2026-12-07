package audio

import (
	"math"
	"math/rand"
	"testing"
)

func TestEstimateTremoloFindsRateAndDepth(t *testing.T) {
	signal := signalAt(testRate, tremoloSignal(testRate, 220, 5, 0.6))
	rate, depth := EstimateTremolo(signal)

	if !rate.Valid() || !depth.Valid() {
		t.Fatalf("rate = %+v depth = %+v, want both measured", rate, depth)
	}
	if math.Abs(rate.Value-5) > 0.5 {
		t.Fatalf("rate = %.2f Hz, want 5 Hz within 0.5", rate.Value)
	}
	if depth.Value < 0.45 || depth.Value > 0.75 {
		t.Fatalf("depth = %.2f, want about 0.6", depth.Value)
	}
}

func TestEstimateTremoloRejectsShallowModulation(t *testing.T) {
	rate, depth := EstimateTremolo(signalAt(testRate, tremoloSignal(testRate, 220, 5, 0.3)))
	if rate.Valid() || depth.Valid() {
		t.Fatalf("rate = %+v depth = %+v, want unmeasured for a 30%% swell", rate, depth)
	}
}

func TestEstimateTremoloRejectsPhraseGaps(t *testing.T) {
	samples := make([]float64, testRate*3)
	for i := range samples {
		t := float64(i) / float64(testRate)
		if math.Mod(t, 1.2) < 0.6 {
			samples[i] = math.Sin(2 * math.Pi * 220 * t)
		}
	}
	normalize(samples, 0.8)

	rate, depth := EstimateTremolo(signalAt(testRate, samples))
	if rate.Valid() || depth.Valid() {
		t.Fatalf("rate = %+v depth = %+v, want unmeasured for a gapped phrase", rate, depth)
	}
}

func TestEstimateTremoloRejectsARiffThatSwingsWithTheBars(t *testing.T) {
	// Playing, not an effect: irregular short notes over a bar accent swing the
	// level far enough to look deep, but no one rate carries the envelope.
	rate, depth := EstimateTremolo(signalAt(testRate, riffWithBarAccent(testRate)))
	if rate.Valid() || depth.Valid() {
		t.Fatalf("rate = %+v depth = %+v, want unmeasured when no one rate dominates the level", rate, depth)
	}
}

// riffWithBarAccent is irregular 50-80 ms notes over gaps, all of them scaled
// by a bar-level accent at 0.8 Hz.
func riffWithBarAccent(sampleRate int) []float64 {
	samples := make([]float64, sampleRate*8)
	accent := func(i int) float64 {
		return 1 + 0.3*math.Sin(2*math.Pi*0.8*float64(i)/float64(sampleRate))
	}
	level := make([]float64, len(samples))
	for i := range level {
		level[i] = 0.3 * accent(i)
	}
	rng := rand.New(rand.NewSource(7))
	for position := 0; position < len(samples); {
		note := int((0.05 + 0.03*rng.Float64()) * float64(sampleRate))
		gap := int((0.08 + 0.08*rng.Float64()) * float64(sampleRate))
		for k := 0; k < note && position+k < len(samples); k++ {
			level[position+k] = accent(position + k)
		}
		position += note + gap
	}
	for i := range samples {
		samples[i] = level[i] * math.Sin(2*math.Pi*220*float64(i)/float64(sampleRate))
	}
	normalize(samples, 0.8)
	return samples
}

func TestEstimateTremoloIsSilentWithoutModulation(t *testing.T) {
	rate, depth := EstimateTremolo(signalAt(testRate, sine(220, 2, testRate)))
	if rate.Valid() || depth.Valid() {
		t.Fatalf("rate = %+v depth = %+v, want unmeasured for a steady note", rate, depth)
	}
}

// tremoloSignal is a tone amplitude-modulated at lfoHz.
func tremoloSignal(sampleRate int, hz, lfoHz, depth float64) []float64 {
	samples := make([]float64, sampleRate*3)
	for i := range samples {
		t := float64(i) / float64(sampleRate)
		level := 1 + depth*math.Sin(2*math.Pi*lfoHz*t)
		samples[i] = level * math.Sin(2*math.Pi*hz*t)
	}
	normalize(samples, 0.8)
	return samples
}
