package audio

import (
	"math"

	"gonum.org/v1/gonum/dsp/fourier"
)

// The mic-distance search band is 0.1 to 3 ms of quefrency, i.e. a reflection
// path of 1.7 cm to 51 cm. A note's own harmonic comb sits at 1/f0 (at least
// 12 ms above 80 Hz), and a delay effect moves its comb, so a fixed peak in
// this band is a reflection, not the instrument or an effect.
const (
	micMinQuefrencySeconds = 0.0001
	micMaxQuefrencySeconds = 0.003
	micMinProminence       = 3
	soundSpeedMetersPerSec = 343
)

// EstimateMicDistance reads the fixed ripple a close reflection leaves on the
// spectrum and returns the microphone distance in metres. A sample without a
// reflection comb (a DI, an amp sim, a free-field mic) reports unmeasured.
func EstimateMicDistance(spectrum Spectrum) Measurement {
	cepstrum := spectrum.cepstrum()
	if len(cepstrum) == 0 || spectrum.SampleRate <= 0 {
		return Measurement{}
	}

	low := maxInt(2, int(micMinQuefrencySeconds*float64(spectrum.SampleRate)))
	high := minInt(len(cepstrum)-2, int(micMaxQuefrencySeconds*float64(spectrum.SampleRate)))
	if high <= low {
		return Measurement{}
	}

	peakIndex, peak, ok := micPeak(cepstrum, low, high)
	if !ok {
		return Measurement{}
	}
	median := median(append([]float64(nil), cepstrum[low:high+1]...))
	if peak <= 0 || median <= 0 {
		return Measurement{}
	}

	prominence := peak / median
	if prominence < micMinProminence {
		return Measurement{}
	}
	quefrency := float64(peakIndex) / float64(spectrum.SampleRate)
	distance := soundSpeedMetersPerSec * quefrency / 2
	return Measured(distance, clamp01((prominence-micMinProminence)/10))
}

// micPeak finds a peak inside the band with lower ground on both sides. A
// tone's cepstrum decays monotonically, so its maximum sits on the band edge
// and must not become a distance.
func micPeak(cepstrum []float64, low, high int) (int, float64, bool) {
	index, peak := low, 0.0
	for candidate := low; candidate <= high; candidate++ {
		if cepstrum[candidate] > peak {
			index, peak = candidate, cepstrum[candidate]
		}
	}
	if index <= low || index >= high {
		return 0, 0, false
	}
	if peak < 2*cepstrum[low] || peak < 2*cepstrum[high] {
		return 0, 0, false
	}
	return index, peak, true
}

// cepstrum is the real cepstrum of the log power spectrum: the inverse
// transform of the mean-removed log spectrum. A fixed reflection shows up as a
// peak at its two-way travel time.
func (s Spectrum) cepstrum() []float64 {
	if s.empty() {
		return nil
	}
	bins := len(s.PowerDB)
	size := 2 * (bins - 1)

	mean := 0.0
	for _, level := range s.PowerDB {
		mean += level
	}
	mean /= float64(bins)

	coefficients := make([]complex128, size)
	for bin := 0; bin < bins; bin++ {
		value := complex(s.PowerDB[bin]-mean, 0)
		coefficients[bin] = value
		if bin > 0 && bin < bins-1 {
			coefficients[size-bin] = value
		}
	}

	transform := fourier.NewCmplxFFT(size)
	transformed := make([]complex128, size)
	transform.Sequence(transformed, coefficients)

	cepstrum := make([]float64, size/2)
	for i := range cepstrum {
		cepstrum[i] = math.Abs(real(transformed[i]))
	}
	return cepstrum
}
