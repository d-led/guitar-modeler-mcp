package audio

import (
	"context"
	"math"
	"math/rand"
	"testing"
)

func TestSpectrumCentroidFollowsBrightness(t *testing.T) {
	dark := harmonicTone(82.407, 1, 44100, func(h int) float64 { return 1 / math.Pow(float64(h), 2) })
	bright := harmonicTone(82.407, 1, 44100, func(h int) float64 { return 1 / math.Sqrt(float64(h)) })

	darkCentroid := spectrumOf(t, signalAt(44100, dark), DefaultSpectrumFrame).CentroidHz()
	brightCentroid := spectrumOf(t, signalAt(44100, bright), DefaultSpectrumFrame).CentroidHz()
	if brightCentroid <= darkCentroid {
		t.Fatalf("bright centroid %.1f Hz is not above dark centroid %.1f Hz", brightCentroid, darkCentroid)
	}
}

func TestSpectrumCentroidOfASineIsItsFrequency(t *testing.T) {
	spectrum := spectrumOf(t, signalAt(44100, sine(1000, 1, 44100)), DefaultSpectrumFrame)
	if relative := math.Abs(spectrum.CentroidHz()-1000) / 1000; relative > 0.05 {
		t.Fatalf("centroid = %.1f Hz, want 1000 Hz within 5%%", spectrum.CentroidHz())
	}
}

func TestSpectrumFlatnessSeparatesNoiseFromATone(t *testing.T) {
	noise := make([]float64, 44100)
	source := rand.New(rand.NewSource(1))
	for i := range noise {
		noise[i] = source.Float64()*2 - 1
	}

	noiseFlatness := spectrumOf(t, signalAt(44100, noise), DefaultSpectrumFrame).Flatness()
	toneFlatness := spectrumOf(t, signalAt(44100, sine(440, 1, 44100)), DefaultSpectrumFrame).Flatness()
	if noiseFlatness < 0.4 {
		t.Fatalf("noise flatness = %.3f, want at least 0.4", noiseFlatness)
	}
	if toneFlatness > 0.1 {
		t.Fatalf("tone flatness = %.3f, want at most 0.1", toneFlatness)
	}
	if noiseFlatness <= toneFlatness {
		t.Fatalf("noise flatness %.3f is not above tone flatness %.3f", noiseFlatness, toneFlatness)
	}
}

// Digital silence carries no bins at all: a flat line at 0 dB would read as a
// full-band signal to flatness, the cab cutoffs and the bandwidth alike.
func TestSilenceHasNoSpectrum(t *testing.T) {
	spectrum := spectrumOf(t, signalAt(44100, make([]float64, 44100)), DefaultSpectrumFrame)
	if !spectrum.empty() {
		t.Fatalf("silence produced %d bins", len(spectrum.PowerDB))
	}
	if spectrum.Flatness() != 0 {
		t.Fatalf("silence flatness = %v, want 0", spectrum.Flatness())
	}
}

func TestOctaveBandsPutASineInItsBand(t *testing.T) {
	spectrum := spectrumOf(t, signalAt(44100, sine(1000, 1, 44100)), DefaultSpectrumFrame)
	bands := spectrum.OctaveBandsDB(OctaveBandCentersHz)

	strongest := 0
	for i, value := range bands {
		if value > bands[strongest] {
			strongest = i
		}
	}
	if OctaveBandCentersHz[strongest] != 1000 {
		t.Fatalf("strongest band = %.0f Hz, want 1000 Hz (bands %v)", OctaveBandCentersHz[strongest], bands)
	}
}

func TestPeakFindsASineWithAQualityFactor(t *testing.T) {
	spectrum := spectrumOf(t, signalAt(44100, sine(1000, 1, 44100)), DefaultSpectrumFrame)
	hz, q, shareDB, ok := spectrum.Peak()
	if !ok {
		t.Fatal("a sine must have a peak")
	}
	if relative := math.Abs(hz-1000) / 1000; relative > 0.02 {
		t.Fatalf("peak = %.1f Hz, want 1000 Hz within 2%%", hz)
	}
	if q <= 1 {
		t.Fatalf("q = %.2f, want above 1", q)
	}
	if shareDB > 0 {
		t.Fatalf("share = %.1f dB, want at most 0", shareDB)
	}
}

// spectrumOf is the test-friendly SpectrumOf: it fails instead of returning an
// error.
func spectrumOf(t *testing.T, signal Signal, frameLen int) Spectrum {
	t.Helper()
	spectrum, err := SpectrumOf(context.Background(), signal, frameLen)
	if err != nil {
		t.Fatalf("spectrum: %v", err)
	}
	return spectrum
}

// harmonicTone sums harmonics of f0 with the given amplitude law.
func harmonicTone(f0, seconds float64, sampleRate int, amplitude func(harmonic int) float64) []float64 {
	out := make([]float64, int(seconds*float64(sampleRate)))
	for h := 1; h <= 24; h++ {
		level := amplitude(h)
		if level <= 0 {
			continue
		}
		frequency := f0 * float64(h)
		if frequency >= float64(sampleRate)/2 {
			break
		}
		for i := range out {
			out[i] += level * math.Sin(2*math.Pi*frequency*float64(i)/float64(sampleRate))
		}
	}
	normalize(out, 0.8)
	return out
}

// normalize scales a signal so its peak is the given value.
func normalize(samples []float64, peak float64) {
	largest := 0.0
	for _, value := range samples {
		largest = math.Max(largest, math.Abs(value))
	}
	if largest == 0 {
		return
	}
	scale := peak / largest
	for i := range samples {
		samples[i] *= scale
	}
}

// signalAt wraps samples at a sample rate.
func signalAt(sampleRate int, samples []float64) Signal {
	return Signal{SampleRate: sampleRate, Samples: samples}
}
