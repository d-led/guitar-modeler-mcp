package audio

import (
	"math"
	"sort"

	"gonum.org/v1/gonum/dsp/fourier"
)

// tremoloStepSeconds is the envelope sampling step for modulation analysis;
// 5 ms resolves rates up to 100 Hz, well above the 12 Hz ceiling searched.
const tremoloStepSeconds = 0.005

// EstimateTremolo measures periodic amplitude modulation. A depth below 10%
// is not a tremolo, so both measurements stay unmeasured rather than reporting
// a meaningless rate.
func EstimateTremolo(s Signal) (rateHz, depth Measurement) {
	envelope := envelopeLevels(s, tremoloStepSeconds)
	if len(envelope) < int(2/tremoloStepSeconds) {
		return Measurement{}, Measurement{}
	}

	sorted := append([]float64(nil), envelope...)
	sort.Float64s(sorted)
	p5 := percentileSorted(sorted, 0.05)
	p95 := percentileSorted(sorted, 0.95)
	if p95 <= 0 {
		return Measurement{}, Measurement{}
	}
	modulationDepth := (p95 - p5) / (p95 + p5)
	if modulationDepth < 0.1 {
		return Measurement{}, Measurement{}
	}

	frequency, ok := dominantEnvelopeRate(envelope, 0.5, 12)
	if !ok {
		return Measurement{}, Measurement{}
	}
	return Measured(frequency, 1), Measured(modulationDepth, 1)
}

// dominantEnvelopeRate is the strongest frequency of the mean-removed envelope
// between the given bounds.
func dominantEnvelopeRate(envelope []float64, lowHz, highHz float64) (float64, bool) {
	mean := 0.0
	for _, value := range envelope {
		mean += value
	}
	mean /= float64(len(envelope))

	centred := make([]float64, len(envelope))
	for i, value := range envelope {
		centred[i] = value - mean
	}

	transform := fourier.NewFFT(len(envelope))
	coefficients := transform.Coefficients(make([]complex128, len(envelope)/2+1), centred)

	bestFrequency, bestMagnitude := 0.0, 0.0
	for bin := 1; bin < len(coefficients); bin++ {
		frequency := float64(bin) / (float64(len(envelope)) * tremoloStepSeconds)
		if frequency < lowHz || frequency > highHz {
			continue
		}
		magnitude := math.Hypot(real(coefficients[bin]), imag(coefficients[bin]))
		if magnitude > bestMagnitude {
			bestFrequency, bestMagnitude = frequency, magnitude
		}
	}
	return bestFrequency, bestMagnitude > 0
}
