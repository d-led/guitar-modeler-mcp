package audio

import (
	"context"
	"testing"
)

func TestPitchFrameSupportedUsesTheFrameSpectrum(t *testing.T) {
	signal := signalAt(testRate, sine(220, 1, testRate))
	valid := framePitch{Start: 0, PitchEstimate: PitchEstimate{Hz: 220, Clarity: 0.95}}
	if ok, err := pitchFrameSupported(context.Background(), signal, valid, 4410); err != nil || !ok {
		t.Fatalf("220 Hz frame supported = %v, %v; want true", ok, err)
	}

	octaveLow := framePitch{Start: 0, PitchEstimate: PitchEstimate{Hz: 110, Clarity: 0.95}}
	if ok, err := pitchFrameSupported(context.Background(), signal, octaveLow, 4410); err != nil || ok {
		t.Fatalf("octave-low frame supported = %v, %v; want false", ok, err)
	}
}

func TestValidatePitchFramesDropsUnsupportedFrames(t *testing.T) {
	signal := signalAt(testRate, sine(220, 1, testRate))
	track := F0Track{
		FrameLen: 4410,
		Frames:   2,
		frames: []framePitch{
			{Start: 0, PitchEstimate: PitchEstimate{Hz: 220, Clarity: 0.95}},
			{Start: 10000, PitchEstimate: PitchEstimate{Hz: 110, Clarity: 0.95}},
		},
	}

	validated, err := validatePitchFrames(context.Background(), signal, track)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if validated.Voiced != 1 || len(validated.frames) != 1 {
		t.Fatalf("voiced = %d frames = %d, want one kept frame", validated.Voiced, len(validated.frames))
	}
	if validated.MedianHz != 220 {
		t.Fatalf("median = %.1f Hz, want 220", validated.MedianHz)
	}
}
