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
	plainAmplitudes := []float64{1, 0.001, 0.001, 0.001}
	plain := gainFromEnvelope(harmonicEnvelope{Gains: []Gain{
		gainFromAmplitudes(plainAmplitudes), gainFromAmplitudes(plainAmplitudes),
	}})
	rich := gainFromEnvelope(harmonicEnvelope{Gains: []Gain{
		gainFromAmplitudes(combEnvelope(0.147)), gainFromAmplitudes(combEnvelope(0.147)),
	}})

	if !rich.HarmonicRichnessDB.Valid() || !plain.HarmonicRichnessDB.Valid() {
		t.Fatal("both envelopes must yield a richness")
	}
	if rich.HarmonicRichnessDB.Value <= plain.HarmonicRichnessDB.Value {
		t.Fatalf("rich = %.1f dB is not above plain = %.1f dB",
			rich.HarmonicRichnessDB.Value, plain.HarmonicRichnessDB.Value)
	}
}

// TestAPassageReadsAsItsMiddleFrame: two plain notes and one rich one are a plain
// passage. The old aggregate took the median of each harmonic across the frames,
// so it described a note that was never played.
func TestAPassageReadsAsItsMiddleFrame(t *testing.T) {
	plain := gainFromAmplitudes([]float64{1, 0.001, 0.001, 0.001})
	rich := gainFromAmplitudes(combEnvelope(0.147))
	passage := gainFromEnvelope(harmonicEnvelope{Gains: []Gain{plain, plain, rich}})

	if !passage.HarmonicRichnessDB.Valid() {
		t.Fatal("a passage of three measurable frames must yield a richness")
	}
	if math.Abs(passage.HarmonicRichnessDB.Value-plain.HarmonicRichnessDB.Value) > 0.01 {
		t.Fatalf("passage richness = %.1f dB, want the middle frame's %.1f dB",
			passage.HarmonicRichnessDB.Value, plain.HarmonicRichnessDB.Value)
	}
}

// TestWhereTheWindowStartsDoesNotChangeTheRichness: the same steady note, cut
// from two different offsets, reads the same. Cutting in the middle of a phrase
// used to leave one or two frames and move the answer by 12 dB.
func TestWhereTheWindowStartsDoesNotChangeTheRichness(t *testing.T) {
	signal := signalAt(44100, harmonicTone(110, 2, 44100, func(h int) float64 {
		return 1 / float64(h)
	}))
	atStart := richnessOf(t, signal, 0)
	shifted := richnessOf(t, signal, 3000)

	if !atStart.Valid() || !shifted.Valid() {
		t.Fatalf("both cuts must yield a richness, got %v and %v", atStart, shifted)
	}
	if math.Abs(atStart.Value-shifted.Value) > 1 {
		t.Fatalf("richness moved %.1f dB between cuts of the same note (%.1f vs %.1f)",
			math.Abs(atStart.Value-shifted.Value), atStart.Value, shifted.Value)
	}
}

// richnessOf measures a slice of a signal the way the analyzer does.
func richnessOf(t *testing.T, signal Signal, from int) Measurement {
	t.Helper()
	sliced := signalAt(signal.SampleRate, signal.Samples[from:])
	track, err := TrackF0(context.Background(), sliced, DefaultPitchConfig)
	if err != nil {
		t.Fatalf("pitch track: %v", err)
	}
	envelope, err := measureHarmonics(context.Background(), sliced, track)
	if err != nil {
		t.Fatalf("measure harmonics: %v", err)
	}
	return gainFromEnvelope(envelope).HarmonicRichnessDB
}

// TestAFrameWithLowClarityStillSetsTheTone: the pitch track is validated against
// its own spectrum before the harmonics are read, so a frame whose YIN clarity is
// low is still a frame of a real note.
func TestAFrameWithLowClarityStillSetsTheTone(t *testing.T) {
	signal := signalAt(44100, sine(220, 0.5, 44100))
	track := F0Track{FrameLen: 4410, frames: []framePitch{
		{Start: 0, PitchEstimate: PitchEstimate{Hz: 220, Clarity: 0.2}},
	}}

	envelope, err := measureHarmonics(context.Background(), signal, track)
	if err != nil {
		t.Fatalf("measure harmonics: %v", err)
	}
	if envelope.Frames != 1 {
		t.Fatalf("read %d frames, want the one the track offered", envelope.Frames)
	}
	if !gainFromEnvelope(envelope).HarmonicRichnessDB.Valid() {
		t.Fatal("a note with a known fundamental must yield a richness")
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
