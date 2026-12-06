package audio

import (
	"context"
	"math"
	"testing"
)

func TestFitPickupRatioRecoversTheComb(t *testing.T) {
	cases := []struct {
		name string
		rho  float64
	}{
		{"bridge", 0.062},
		{"middle", 0.147},
		{"neck", 0.239},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			amplitudes := combEnvelope(c.rho)
			fit, ok := fitPickupRatio(amplitudes)
			if !ok {
				t.Fatal("a comb envelope must fit")
			}
			if math.Abs(fit.Rho-c.rho) > 0.01 {
				t.Fatalf("rho = %.3f, want %.3f within 0.01", fit.Rho, c.rho)
			}
			if fit.Confidence < 0.5 {
				t.Fatalf("confidence = %.3f, want at least 0.5", fit.Confidence)
			}
		})
	}
}

func TestFitPickupRatioIsUncertainWithoutAComb(t *testing.T) {
	// A smooth 1/n envelope has no null inside the measured harmonics, so a
	// power law explains it as well as any comb.
	amplitudes := make([]float64, 32)
	for h := range amplitudes {
		amplitudes[h] = 1 / float64(h+1)
	}
	fit, ok := fitPickupRatio(amplitudes)
	if !ok {
		t.Fatal("expected a fit attempt")
	}
	if fit.Confidence >= 0.5 {
		t.Fatalf("confidence = %.3f, want below 0.5 for an envelope without a null", fit.Confidence)
	}
}

func TestGoertzelAmplitudeReadsAFullScaleSine(t *testing.T) {
	frame := sine(1000, 0.1, 44100)
	amplitudes := harmonicAmplitudes(frame, 44100, 1000)
	if relative := math.Abs(amplitudes[0]-1) / 1; relative > 0.02 {
		t.Fatalf("fundamental amplitude = %.4f, want 1 within 2%%", amplitudes[0])
	}
	if amplitudes[1] > 0.02 {
		t.Fatalf("second harmonic = %.4f, want below 0.02", amplitudes[1])
	}
}

func TestGainEnvelopeSeparatesRichFromPlain(t *testing.T) {
	rich := gainFromEnvelope(harmonicEnvelope{Amplitudes: combEnvelope(0.147), Frames: 4})
	plain := gainFromEnvelope(harmonicEnvelope{Amplitudes: []float64{1, 0.001, 0.001, 0.001}, Frames: 4})

	if !rich.HarmonicRichnessDB.Valid() || !plain.HarmonicRichnessDB.Valid() {
		t.Fatal("both envelopes must yield a richness")
	}
	if rich.HarmonicRichnessDB.Value <= plain.HarmonicRichnessDB.Value {
		t.Fatalf("rich = %.1f dB is not above plain = %.1f dB",
			rich.HarmonicRichnessDB.Value, plain.HarmonicRichnessDB.Value)
	}
}

func TestEstimatePickupOnASynthesisedGuitar(t *testing.T) {
	const rho = 0.239
	signal := signalAt(44100, harmonicTone(110, 1, 44100, func(h int) float64 {
		return math.Abs(math.Sin(math.Pi*float64(h)*rho)) / float64(h)
	}))
	track, err := TrackF0(context.Background(), signal, DefaultPitchConfig)
	if err != nil {
		t.Fatalf("track: %v", err)
	}
	position, err := EstimatePickup(context.Background(), signal, track)
	if err != nil {
		t.Fatalf("pickup: %v", err)
	}

	if position.Position != PositionNeck {
		t.Fatalf("position = %q, want neck (ratio %.3f)", position.Position, position.Ratio.Value)
	}
}

// combEnvelope builds a harmonic envelope from a pickup ratio with a 1/n
// power law.
func combEnvelope(rho float64) []float64 {
	amplitudes := make([]float64, maxHarmonic)
	for h := 1; h <= maxHarmonic; h++ {
		amplitudes[h-1] = math.Abs(math.Sin(math.Pi*float64(h)*rho)) / float64(h)
	}
	return amplitudes
}
