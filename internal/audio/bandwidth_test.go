package audio

import (
	"math"
	"math/rand"
	"testing"

	"gonum.org/v1/gonum/dsp/fourier"
)

// cappedNoise is white noise with everything above capHz removed, which is
// what a lossy codec's low-pass leaves behind.
func cappedNoise(rate int, capHz float64, seconds float64) []float64 {
	count := int(seconds * float64(rate))
	noise := make([]float64, count)
	source := rand.New(rand.NewSource(11))
	for i := range noise {
		noise[i] = source.Float64()*2 - 1
	}

	transform := fourier.NewFFT(count)
	bins := transform.Coefficients(nil, noise)
	cutoff := int(capHz / (float64(rate) / float64(count)))
	for k := cutoff; k < len(bins); k++ {
		bins[k] = 0
	}
	return transform.Sequence(nil, bins)
}

func TestUsableBandwidthOfAFullBandRecordingReachesTheSampleRateLimit(t *testing.T) {
	const rate = 44100
	spectrum := spectrumOf(t, signalAt(rate, cappedNoise(rate, rate/2-100, 1)), DefaultSpectrumFrame)

	bandwidth := EstimateUsableBandwidth(spectrum)
	if !bandwidth.Valid() {
		t.Fatal("a full-band recording reported no bandwidth")
	}
	if limit := float64(rate) / 2; math.Abs(bandwidth.Value-limit)/limit > 0.05 {
		t.Fatalf("bandwidth = %.0f Hz, want the %.0f Hz limit within 5%%", bandwidth.Value, limit)
	}
}

func TestUsableBandwidthStopsWhereTheCodecDoes(t *testing.T) {
	const rate = 44100
	spectrum := spectrumOf(t, signalAt(rate, cappedNoise(rate, 8000, 1)), DefaultSpectrumFrame)

	bandwidth := EstimateUsableBandwidth(spectrum)
	if math.Abs(bandwidth.Value-8000)/8000 > 0.05 {
		t.Fatalf("bandwidth = %.0f Hz, want the 8000 Hz cap within 5%%", bandwidth.Value)
	}
}

func TestUsableBandwidthOfSilenceIsUnmeasured(t *testing.T) {
	spectrum := spectrumOf(t, signalAt(44100, make([]float64, 44100)), DefaultSpectrumFrame)
	if EstimateUsableBandwidth(spectrum).Valid() {
		t.Fatal("silence reported a bandwidth")
	}
}
