package audio

import (
	"context"
	"testing"
)

func TestYinBoundsValidatesAndClamps(t *testing.T) {
	cases := []struct {
		name       string
		frameLen   int
		sampleRate int
		minHz      float64
		maxHz      float64
		wantOK     bool
	}{
		{"no sample rate", 1000, 0, 30, 1500, false},
		{"no minimum", 1000, 44100, 0, 1500, false},
		{"inverted range", 1000, 44100, 1500, 30, false},
		{"frame too short", 0, 44100, 30, 1500, false},
		{"lags clamp to the window", 100, 44100, 30, 1500, true},
		{"minimum lag floor", 200, 1000, 30, 1500, true},
		{"empty lag range", 100, 60, 30, 1500, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, minTau, maxTau, ok := yinBounds(c.frameLen, c.sampleRate, c.minHz, c.maxHz)
			if ok != c.wantOK {
				t.Fatalf("ok = %v, want %v", ok, c.wantOK)
			}
			if ok && maxTau <= minTau {
				t.Fatalf("lags [%d, %d] are not a valid range", minTau, maxTau)
			}
		})
	}
}

func TestMeasureHarmonicsWithoutAFrameLength(t *testing.T) {
	envelope, err := measureHarmonics(context.Background(), Signal{SampleRate: 44100}, F0Track{})
	if err != nil {
		t.Fatalf("measure harmonics: %v", err)
	}
	if envelope.Frames != 0 || len(envelope.Amplitudes) != 0 {
		t.Fatalf("envelope = %+v, want empty", envelope)
	}
}

// TestHarmonicSamplesSkipOnlyFramesThatCannotBeRead: a frame that runs past the
// signal or has no fundamental cannot be read, but a frame whose YIN clarity is
// low can. Clarity was gating here as well, which left one frame of a hundred
// on played material and made the richness depend on where the window started.
func TestHarmonicSamplesSkipOnlyFramesThatCannotBeRead(t *testing.T) {
	signal := signalAt(44100, sine(220, 0.5, 44100))
	track := F0Track{
		FrameLen: 4410,
		frames: []framePitch{
			{Start: 0, PitchEstimate: PitchEstimate{Hz: 220, Clarity: 0.5}},
			{Start: 40000, PitchEstimate: PitchEstimate{Hz: 220, Clarity: 0.95}},
			{Start: 1000, PitchEstimate: PitchEstimate{Hz: 0, Clarity: 0.95}},
		},
	}

	samples, err := harmonicSamples(context.Background(), signal, track)
	if err != nil {
		t.Fatalf("harmonic samples: %v", err)
	}
	if len(samples) != 1 {
		t.Fatalf("read %d frames, want the one inside the signal with a fundamental", len(samples))
	}
	if len(samples[0]) != maxHarmonic {
		t.Fatalf("frame offers %d harmonics, want %d", len(samples[0]), maxHarmonic)
	}
}

func TestMeasureHarmonicsHonoursCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	signal := signalAt(44100, sine(220, 0.5, 44100))
	track := F0Track{FrameLen: 4410, frames: []framePitch{{Start: 0, PitchEstimate: PitchEstimate{Hz: 220, Clarity: 0.95}}}}
	if _, err := measureHarmonics(ctx, signal, track); err == nil {
		t.Fatal("a cancelled context must stop harmonic measurement")
	}
}
