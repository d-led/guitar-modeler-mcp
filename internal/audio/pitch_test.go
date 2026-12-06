package audio

import (
	"context"
	"math"
	"testing"
)

func TestEstimateF0OnASine(t *testing.T) {
	cases := []struct {
		name string
		hz   float64
	}{
		{"bass low E", 41.2},
		{"guitar low E", 82.407},
		{"guitar high E", 329.63},
		{"guitar high D", 587.33},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			signal := sine(c.hz, 0.2, 44100)
			estimate, ok := EstimateF0(signal, 44100, DefaultPitchConfig.MinHz, DefaultPitchConfig.MaxHz)
			if !ok {
				t.Fatal("a pure sine must be voiced")
			}
			if relative := math.Abs(estimate.Hz-c.hz) / c.hz; relative > 0.01 {
				t.Fatalf("f0 = %.2f Hz, want %.2f Hz within 1%%", estimate.Hz, c.hz)
			}
			if estimate.Clarity < 0.9 {
				t.Fatalf("clarity = %.3f, want at least 0.9", estimate.Clarity)
			}
		})
	}
}

func TestEstimateF0IsSilentOnSilence(t *testing.T) {
	signal := make([]float64, 4410)
	if _, ok := EstimateF0(signal, 44100, 30, 1500); ok {
		t.Fatal("silence must not be voiced")
	}
}

func TestEstimateF0FindsTheFundamentalOfAHarmonicTone(t *testing.T) {
	const f0 = 82.407
	samples := make([]float64, 8820)
	for n := 1; n <= 8; n++ {
		for i := range samples {
			samples[i] += math.Sin(2*math.Pi*float64(n)*f0*float64(i)/44100) / float64(n)
		}
	}
	estimate, ok := EstimateF0(samples, 44100, 30, 1500)
	if !ok {
		t.Fatal("a harmonic tone must be voiced")
	}
	if relative := math.Abs(estimate.Hz-f0) / f0; relative > 0.01 {
		t.Fatalf("f0 = %.2f Hz, want %.2f Hz within 1%%", estimate.Hz, f0)
	}
}

func TestTrackF0SummarisesVoicedFrames(t *testing.T) {
	signal := Signal{SampleRate: 44100, Samples: sine(82.407, 0.5, 44100)}
	track, err := TrackF0(context.Background(), signal, DefaultPitchConfig)
	if err != nil {
		t.Fatalf("track: %v", err)
	}

	if track.Frames == 0 || track.Voiced == 0 {
		t.Fatalf("frames=%d voiced=%d, want both positive", track.Frames, track.Voiced)
	}
	if relative := math.Abs(track.MedianHz-82.407) / 82.407; relative > 0.01 {
		t.Fatalf("median f0 = %.2f Hz, want 82.41 Hz within 1%%", track.MedianHz)
	}
	if track.MinHz > track.MedianHz || track.MaxHz < track.MedianHz {
		t.Fatalf("range [%.2f, %.2f] does not contain the median %.2f", track.MinHz, track.MaxHz, track.MedianHz)
	}
}

func TestTrackF0OnSilenceHasNoVoicedFrames(t *testing.T) {
	track, err := TrackF0(context.Background(), Signal{SampleRate: 44100, Samples: make([]float64, 44100)}, DefaultPitchConfig)
	if err != nil {
		t.Fatalf("track: %v", err)
	}
	if track.Voiced != 0 {
		t.Fatalf("voiced = %d, want 0", track.Voiced)
	}
	if track.MedianHz != 0 {
		t.Fatalf("median = %v, want 0", track.MedianHz)
	}
}

// sine builds a windowed sine at full scale.
func sine(hz, seconds float64, sampleRate int) []float64 {
	count := int(seconds * float64(sampleRate))
	out := make([]float64, count)
	for i := range out {
		out[i] = math.Sin(2 * math.Pi * hz * float64(i) / float64(sampleRate))
	}
	return out
}
