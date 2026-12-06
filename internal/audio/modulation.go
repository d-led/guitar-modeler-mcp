package audio

import (
	"math"
	"sort"

	"gonum.org/v1/gonum/dsp/fourier"
)

// tremoloStepSeconds is the envelope sampling step for modulation analysis;
// 5 ms resolves rates up to 100 Hz, well above the 12 Hz ceiling searched.
const tremoloStepSeconds = 0.005

// Tremolo must be deep, gapless and periodic: a phrase envelope with silent
// gaps or shallow swells is not a tremolo.
const (
	minTremoloDepth  = 0.5
	minTremoloCycles = 4
	minTremoloFloor  = 0.15
)

// EstimateTremolo measures periodic amplitude modulation. A depth below 50%,
// a signal that mutes between phrases, or fewer than four cycles leaves both
// measurements unmeasured rather than reporting a phrase as an effect.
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
	if modulationDepth < minTremoloDepth {
		return Measurement{}, Measurement{}
	}
	if p5/p95 < minTremoloFloor {
		// Near-silent gaps: this is playing, not a tremolo.
		return Measurement{}, Measurement{}
	}

	frequency, ok := dominantEnvelopeRate(envelope, 0.5, 12)
	if !ok || frequency*s.Duration().Seconds() < minTremoloCycles {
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
