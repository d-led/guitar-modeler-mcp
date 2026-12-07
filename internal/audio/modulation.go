package audio

import (
	"math"
	"sort"

	"gonum.org/v1/gonum/dsp/fourier"
)

// tremoloStepSeconds is the envelope sampling step for modulation analysis;
// 5 ms resolves rates up to 100 Hz, well above the 12 Hz ceiling searched.
const tremoloStepSeconds = 0.005

// Tremolo must be deep, gapless, periodic and single-rate: a phrase envelope
// with silent gaps, shallow swells, or a level that keeps swinging at many
// rates at once is not a tremolo. On a dense riff the strongest envelope
// component carries about 7% of the modulation energy; an effect carries most
// of it.
const (
	minTremoloDepth  = 0.5
	minTremoloCycles = 4
	minTremoloFloor  = 0.15
	minTremoloPurity = 0.35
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

	frequency, purity, ok := dominantEnvelopeRate(envelope, 0.5, 12)
	if !ok || purity < minTremoloPurity || frequency*s.Duration().Seconds() < minTremoloCycles {
		return Measurement{}, Measurement{}
	}
	return Measured(frequency, 1), Measured(modulationDepth, 1)
}

// dominantEnvelopeRate is the strongest frequency of the mean-removed envelope
// between the given bounds, and the share of the band's power that frequency
// carries.
func dominantEnvelopeRate(envelope []float64, lowHz, highHz float64) (float64, float64, bool) {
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

	bestFrequency, bestMagnitude, bandPower := 0.0, 0.0, 0.0
	for bin := 1; bin < len(coefficients); bin++ {
		frequency := float64(bin) / (float64(len(envelope)) * tremoloStepSeconds)
		if frequency < lowHz || frequency > highHz {
			continue
		}
		magnitude := math.Hypot(real(coefficients[bin]), imag(coefficients[bin]))
		bandPower += magnitude * magnitude
		if magnitude > bestMagnitude {
			bestFrequency, bestMagnitude = frequency, magnitude
		}
	}
	if bandPower <= 0 {
		return 0, 0, false
	}
	return bestFrequency, bestMagnitude * bestMagnitude / bandPower, true
}
