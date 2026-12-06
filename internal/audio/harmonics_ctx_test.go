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

func TestHarmonicSamplesSkipUnclearAndOutOfRangeFrames(t *testing.T) {
	signal := signalAt(44100, sine(220, 0.5, 44100))
	track := F0Track{
		FrameLen: 4410,
		frames: []framePitch{
			{Start: 0, PitchEstimate: PitchEstimate{Hz: 220, Clarity: 0.5}},
			{Start: 40000, PitchEstimate: PitchEstimate{Hz: 220, Clarity: 0.95}},
		},
	}

	samples, used, err := harmonicSamples(context.Background(), signal, track)
	if err != nil {
		t.Fatalf("harmonic samples: %v", err)
	}
	if used != 0 {
		t.Fatalf("used = %d, want both frames skipped", used)
	}
	if len(samples) != maxHarmonic {
		t.Fatalf("samples = %d harmonics, want %d empty ones", len(samples), maxHarmonic)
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
