package audio

import (
	"context"
	"math"
)

// maxHarmonic caps the harmonics used for the pickup fit. Above this the
// aperture smoothing and the string's own decay dominate the envelope.
const maxHarmonic = 32

// minHarmonicFit is the fewest harmonics a comb fit needs to be meaningful.
const minHarmonicFit = 6

// identifiabilityRatio is how many harmonics must fit before the first null
// for the comb to be distinguishable from a plain power-law tilt.
const identifiabilityRatio = 1.5

// minPickupConfidence is the fit quality required to name a switch position.
// It is high because the ratio-to-position mapping assumes a common pickup
// layout: a longer or shorter scale shifts every position, so a weakly
// identified comb must not be turned into an instruction.
const minPickupConfidence = 0.8

// harmonicEnvelope is what the track's frames say about the harmonic series: the
// median amplitude of every harmonic across the frames, which the pickup comb
// fit reads, and one Gain per frame, which richness reads. Index 0 holds the
// fundamental.
type harmonicEnvelope struct {
	Amplitudes []float64
	Gains      []Gain
	Frames     int
}

// measureHarmonics reads the harmonic series the track offers. Every frame the
// caller supplies is used: the track has already been validated against its own
// spectrum, and a second gate on YIN clarity threw away all but one or two
// frames of a played passage - which is what made the richness jump between
// clean and crunch when the same audio was cut at a slightly different start.
func measureHarmonics(ctx context.Context, s Signal, track F0Track) (harmonicEnvelope, error) {
	samples, err := harmonicSamples(ctx, s, track)
	if err != nil {
		return harmonicEnvelope{}, err
	}
	return harmonicEnvelope{
		Amplitudes: medianAmplitudes(samples),
		Gains:      frameGains(samples),
		Frames:     len(samples),
	}, nil
}

// harmonicSamples collects one harmonic-amplitude slice per frame that fits
// inside the signal and carries a fundamental.
func harmonicSamples(ctx context.Context, s Signal, track F0Track) ([][]float64, error) {
	if track.FrameLen <= 0 {
		return nil, nil
	}
	var samples [][]float64
	for _, frame := range track.frames {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		end := frame.Start + track.FrameLen
		if frame.Hz <= 0 || frame.Start < 0 || end > len(s.Samples) {
			continue
		}
		samples = append(samples, harmonicAmplitudes(s.Samples[frame.Start:end], s.SampleRate, frame.Hz))
	}
	return samples, nil
}

// medianAmplitudes is the median of each harmonic across the frames.
func medianAmplitudes(samples [][]float64) []float64 {
	if len(samples) == 0 {
		return nil
	}
	envelope := make([]float64, len(samples[0]))
	for h := range envelope {
		column := make([]float64, 0, len(samples))
		for _, frame := range samples {
			column = append(column, frame[h])
		}
		envelope[h] = median(column)
	}
	return envelope
}

// frameGains reads the harmonic structure of every frame on its own.
func frameGains(samples [][]float64) []Gain {
	gains := make([]Gain, 0, len(samples))
	for _, amplitudes := range samples {
		if gain := gainFromAmplitudes(amplitudes); gain.HarmonicRichnessDB.Valid() {
			gains = append(gains, gain)
		}
	}
	return gains
}

// harmonicAmplitudes measures the first maxHarmonic harmonics at multiples of
// f0, leaving zeros above Nyquist.
func harmonicAmplitudes(frame []float64, sampleRate int, f0 float64) []float64 {
	amplitudes := make([]float64, maxHarmonic)
	if sampleRate <= 0 || f0 <= 0 || len(frame) < 2 {
		return amplitudes
	}
	window := hann(len(frame))
	coherentGain := windowSum(window)
	nyquist := float64(sampleRate) / 2
	for h := 1; h <= maxHarmonic; h++ {
		freq := float64(h) * f0
		if freq >= nyquist {
			break
		}
		amplitudes[h-1] = goertzelAmplitude(frame, window, sampleRate, freq, coherentGain)
	}
	return amplitudes
}

// goertzelAmplitude returns the amplitude of one frequency component of a
// windowed signal, normalised so a full-scale sine reads 1.
func goertzelAmplitude(x, window []float64, sampleRate int, freq, coherentGain float64) float64 {
	if coherentGain <= 0 {
		return 0
	}
	coefficient := 2 * math.Cos(2*math.Pi*freq/float64(sampleRate))
	var previous, previousPrevious float64
	for i, value := range x {
		current := value*window[i] + coefficient*previous - previousPrevious
		previousPrevious = previous
		previous = current
	}
	power := previous*previous + previousPrevious*previousPrevious - coefficient*previous*previousPrevious
	return 2 * math.Sqrt(math.Max(power, 0)) / coherentGain
}

// minPickupRatio is the smallest ratio the grid considers: a pickup closer to
// the bridge has its first null above the useful harmonics.
const minPickupRatio = 0.02

// pickupFit is one fitted pickup distance ratio.
type pickupFit struct {
	Rho        float64
	Confidence float64
}

// fitPickupRatio fits A_n = g |sin(pi n rho)| n^alpha and reports rho with the
// share of the envelope's structure that the comb explains beyond a plain
// power law. A smooth envelope therefore yields low confidence rather than a
// spurious ratio: without a null the two models are indistinguishable.
func fitPickupRatio(amplitudes []float64) (pickupFit, bool) {
	harmonics, scale := usableHarmonics(amplitudes)
	if len(harmonics) < minHarmonicFit || scale <= 0 {
		return pickupFit{}, false
	}

	baseline := combFitR2(harmonics, amplitudes, scale, 0)
	bestRho, bestR2 := 0.0, math.Inf(-1)
	// Start the grid where a null falls well inside the measured harmonics; a
	// null at the last harmonic is weak evidence and aliases the power law.
	start := identifiabilityRatio / float64(harmonics[len(harmonics)-1])
	for rho := math.Max(minPickupRatio, start); rho <= 0.44; rho += 0.001 {
		if r2 := combFitR2(harmonics, amplitudes, scale, rho); r2 > bestR2 {
			bestR2, bestRho = r2, rho
		}
	}
	if math.IsInf(bestR2, -1) {
		return pickupFit{}, false
	}
	if bestRho <= math.Max(minPickupRatio, start)+0.001 {
		// The best fit sits on the grid edge: no null was observed, so the
		// ratio is not identifiable and must not be named.
		return pickupFit{Rho: bestRho, Confidence: 0}, true
	}

	improvement := (bestR2 - baseline) / math.Max(1-baseline, 1e-9)
	return pickupFit{Rho: bestRho, Confidence: clamp01(improvement)}, true
}

// usableHarmonics returns the 1-based harmonic numbers within 60 dB of the
// strongest, and that strongest amplitude for normalisation. The floor drops
// window leakage at harmonics the instrument does not actually produce.
func usableHarmonics(amplitudes []float64) ([]int, float64) {
	scale := 0.0
	for _, amplitude := range amplitudes {
		if amplitude > 0 && !math.IsNaN(amplitude) && !math.IsInf(amplitude, 0) {
			scale = math.Max(scale, amplitude)
		}
	}
	floor := scale * 1e-3
	harmonics := make([]int, 0, len(amplitudes))
	for index, amplitude := range amplitudes {
		if amplitude > 0 && amplitude >= floor {
			harmonics = append(harmonics, index+1)
		}
	}
	return harmonics, scale
}

// combFitR2 is the coefficient of determination of the observed log envelope
// against a power law plus the comb |sin(pi n rho)|. The total variance is
// taken from the observed envelope, not from the comb-corrected values, so the
// score is comparable between candidate rho values. rho <= 0 means no comb.
func combFitR2(harmonics []int, amplitudes []float64, scale, rho float64) float64 {
	comb := func(h int) float64 {
		if rho <= 0 {
			return 1
		}
		return math.Max(math.Abs(math.Sin(math.Pi*float64(h)*rho)), 1e-3)
	}

	n := float64(len(harmonics))
	var sumX, sumY, sumXX, sumXY, sumObserved float64
	for _, h := range harmonics {
		x := math.Log(float64(h))
		observed := math.Log(amplitudes[h-1] / scale)
		sumX += x
		sumY += observed - math.Log(comb(h))
		sumXX += x * x
		sumXY += x * (observed - math.Log(comb(h)))
		sumObserved += observed
	}
	denominator := n*sumXX - sumX*sumX
	if denominator == 0 {
		return 0
	}
	slope := (n*sumXY - sumX*sumY) / denominator
	intercept := (sumY - slope*sumX) / n
	meanObserved := sumObserved / n

	residual, total := 0.0, 0.0
	for _, h := range harmonics {
		x := math.Log(float64(h))
		observed := math.Log(amplitudes[h-1] / scale)
		predicted := intercept + slope*x + math.Log(comb(h))
		residual += (observed - predicted) * (observed - predicted)
		total += (observed - meanObserved) * (observed - meanObserved)
	}
	if total == 0 {
		return 0
	}
	return 1 - residual/total
}

// EstimatePickup measures the pickup distance ratio and names the switch
// position it implies.
func EstimatePickup(ctx context.Context, s Signal, track F0Track) (Pickup, error) {
	envelope, err := measureHarmonics(ctx, s, track)
	if err != nil {
		return Pickup{}, err
	}
	return pickupFromEnvelope(envelope), nil
}

// gainFromEnvelope is the typical frame's harmonic structure: the median of each
// measure across the frames. A passage of several notes is described by its
// middle frame, never by a mix of harmonics taken from different notes, which is
// how a window of mixed playing came to report a richness no single note had.
func gainFromEnvelope(envelope harmonicEnvelope) Gain {
	if len(envelope.Gains) == 0 {
		return Gain{}
	}
	return Gain{
		HarmonicRichnessDB: medianMeasurement(envelope.Gains, func(g Gain) Measurement { return g.HarmonicRichnessDB }),
		HarmonicSlopeDBOct: medianMeasurement(envelope.Gains, func(g Gain) Measurement { return g.HarmonicSlopeDBOct }),
		OddEvenDB:          medianMeasurement(envelope.Gains, func(g Gain) Measurement { return g.OddEvenDB }),
	}
}

// medianMeasurement is the median of one measure across frames.
func medianMeasurement(gains []Gain, pick func(Gain) Measurement) Measurement {
	values := make([]float64, 0, len(gains))
	for _, g := range gains {
		if m := pick(g); m.Valid() {
			values = append(values, m.Value)
		}
	}
	if len(values) == 0 {
		return Measurement{}
	}
	return Measured(median(values), 1)
}

// gainFromAmplitudes describes one frame's harmonic structure: how rich it is,
// how fast it decays, and how symmetric it is.
func gainFromAmplitudes(amplitudes []float64) Gain {
	if len(amplitudes) < 4 {
		return Gain{}
	}
	fundamental := amplitudes[0]
	if fundamental <= 0 {
		return Gain{}
	}

	upper := 0.0
	for h := 1; h < len(amplitudes); h++ {
		upper += amplitudes[h]
	}

	var gain Gain
	gain.HarmonicRichnessDB = Measured(20*math.Log10(upper/fundamental+1e-12), 1)
	gain.HarmonicSlopeDBOct = Measured(harmonicSlopeDBPerOctave(amplitudes), 1)

	even := amplitudes[1] + indexOrZero(amplitudes, 3)
	odd := indexOrZero(amplitudes, 2) + indexOrZero(amplitudes, 4)
	if even > 0 && odd > 0 {
		gain.OddEvenDB = Measured(20*math.Log10(odd/even), 1)
	}
	return gain
}

// harmonicSlopeDBPerOctave fits 20 log10 A_n against log2 n.
func harmonicSlopeDBPerOctave(amplitudes []float64) float64 {
	var count, sumX, sumY, sumXX, sumXY float64
	for h, amplitude := range amplitudes {
		if amplitude <= 0 {
			continue
		}
		x := math.Log2(float64(h + 1))
		y := 20 * math.Log10(amplitude)
		count++
		sumX += x
		sumY += y
		sumXX += x * x
		sumXY += x * y
	}
	denominator := count*sumXX - sumX*sumX
	if count < 2 || denominator == 0 {
		return 0
	}
	return (count*sumXY - sumX*sumY) / denominator
}

// indexOrZero reads a harmonic amplitude, treating a missing one as zero.
func indexOrZero(values []float64, index int) float64 {
	if index < 0 || index >= len(values) {
		return 0
	}
	return values[index]
}

// clamp01 limits a value to [0, 1].
func clamp01(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return math.Min(1, math.Max(0, v))
}
