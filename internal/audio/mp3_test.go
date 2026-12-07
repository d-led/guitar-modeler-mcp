package audio

import (
	"context"
	"math"
	"testing"
)

// TestAnMP3IsReadableAsATake: a take straight from a phone or a video arrives as
// MP3, and the tool has to read it without a converter in the middle.
func TestAnMP3IsReadableAsATake(t *testing.T) {
	signal, err := OpenAudio("testdata/tone-440.mp3")
	if err != nil {
		t.Fatalf("open the MP3: %v", err)
	}
	if signal.SampleRate != 44100 {
		t.Errorf("sample rate = %d Hz, want 44100", signal.SampleRate)
	}
	// An MP3 stores whole frames, 1152 samples each, so a half-second tone is
	// padded to the frame that holds its last sample.
	if seconds := float64(len(signal.Samples)) / float64(signal.SampleRate); math.Abs(seconds-0.5) > 0.1 {
		t.Errorf("the tone lasts %.3f s, want about 0.5", seconds)
	}

	f0, ok := EstimateF0(signal.Samples, signal.SampleRate, 80, 1200)
	if !ok {
		t.Fatal("the decoded tone has no pitch")
	}
	if math.Abs(f0.Hz-440) > 5 {
		t.Errorf("decoded pitch = %.1f Hz, want 440", f0.Hz)
	}
	// A tone that decodes as sound has no offset and keeps a sine's peak-to-RMS
	// ratio: a misread sign bit would shift every sample and flatten both.
	if offset := meanOf(signal.Samples); math.Abs(offset) > 0.01 {
		t.Errorf("the decoded tone sits at %+.3f, want it centred on zero", offset)
	}
	if crest := EstimateCrestFactor(signal); math.Abs(crest.Value-3.01) > 1 {
		t.Errorf("the decoded sine has a %.2f dB crest, want it near a sine's 3", crest.Value)
	}
}

// TestAnMP3IsAnalysedLikeAnyOtherTake: the price of a compressed take is a
// quieter high end, not a dead end: the profile still comes out.
func TestAnMP3IsAnalysedLikeAnyOtherTake(t *testing.T) {
	profile, err := AnalyzeFile(context.Background(), "testdata/tone-440.mp3", Provenance{}, FileOptions{})
	if err != nil {
		t.Fatalf("analyse the MP3: %v", err)
	}
	if !profile.Loudness.IntegratedLUFS.Valid() {
		t.Fatalf("the profile of an MP3 is empty: %+v", profile)
	}
}
