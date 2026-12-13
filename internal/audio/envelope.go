package audio

import (
	"math"
	"sort"
)

// envelopeWindowSeconds is the RMS window used to trace the amplitude
// envelope; 5 ms is short enough to see a pick attack.
const envelopeWindowSeconds = 0.005

// maxAttackSeconds is the longest rise a pluck can have. Anything slower is a
// swell or the loudest part of a performance, not an attack.
const maxAttackSeconds = 0.25

// EstimateAttack returns the 10-90% rise time of the first note in ms. A
// signal whose onset is already past the first frame is unmeasurable and
// reports an empty Measurement.
func EstimateAttack(s Signal) Measurement {
	if s.SampleRate <= 0 || len(s.Samples) == 0 {
		return Measurement{}
	}
	envelope := movingRMS(s.Samples, maxInt(1, int(envelopeWindowSeconds*float64(s.SampleRate))))

	peak, peakIndex := 0.0, 0
	for i, value := range envelope {
		if value > peak {
			peak, peakIndex = value, i
		}
	}
	if peak < 1e-3 {
		return Measurement{}
	}

	rise := envelope[:peakIndex+1]
	start := firstAtLeast(rise, 0.1*peak)
	if start < 0 {
		return Measurement{}
	}
	end := firstAtLeast(rise[start:], 0.9*peak)
	if end < 0 {
		return Measurement{}
	}

	attackMS := float64(end) / float64(s.SampleRate) * 1000
	if attackMS > maxAttackSeconds*1000 {
		return Measurement{}
	}
	return Measured(attackMS, clamp01(peak/0.05))
}

// EstimateLoudnessRange returns the spread between the 10th and 90th
// percentile of 400 ms loudness, in dB.
func EstimateLoudnessRange(s Signal) Measurement {
	window := int(0.4 * float64(s.SampleRate))
	hop := int(0.1 * float64(s.SampleRate))
	if window <= 0 || hop <= 0 || len(s.Samples) < window {
		return Measurement{}
	}

	var levels []float64
	for start := 0; start+window <= len(s.Samples); start += hop {
		level := rms(s.Samples[start : start+window])
		if level > 0 {
			levels = append(levels, 20*math.Log10(level))
		}
	}
	if len(levels) < 3 {
		return Measurement{}
	}
	sort.Float64s(levels)
	rangeDB := percentileSorted(levels, 0.90) - percentileSorted(levels, 0.10)
	return Measured(rangeDB, 1)
}

// EstimateSustain is the level 500 ms after the onset relative to the level at
// 50 ms: near 1 for a sustained tone, well below 1 for a plucked decay.
func EstimateSustain(s Signal) Measurement {
	if s.SampleRate <= 0 || len(s.Samples) == 0 {
		return Measurement{}
	}
	window := maxInt(1, int(0.05*float64(s.SampleRate)))
	envelope := movingRMS(s.Samples, maxInt(1, int(envelopeWindowSeconds*float64(s.SampleRate))))
	peak, _ := peakOf(envelope)
	if peak < 1e-3 {
		return Measurement{}
	}
	onset := firstAtLeast(envelope, 0.5*peak)

	early := onset + int(0.05*float64(s.SampleRate))
	late := onset + int(0.5*float64(s.SampleRate))
	if late+window > len(s.Samples) {
		return Measurement{}
	}

	earlyLevel := rms(s.Samples[early : early+window])
	lateLevel := rms(s.Samples[late : late+window])
	if earlyLevel <= 0 {
		return Measurement{}
	}
	return Measured(lateLevel/earlyLevel, 1)
}

// decayRangeDB is the fall the decay rate is measured over. A string's fall is
// close to exponential only near the top; further down the room bends the
// curve, so the rate is quoted for this range.
const decayRangeDB = 10

// decayMinSpanDB is the smallest fall that counts as a decay. A note held at
// one level has a slope, but no decay worth reporting.
const decayMinSpanDB = 6

// decayEnvelopeSeconds is the RMS window for the decay fit. It must span
// several periods of the lowest string: a shorter window makes the envelope
// ripple with the waveform, and no line fits that.
const decayEnvelopeSeconds = 0.04

// EstimateDecay returns how fast the note's level falls, in dB per second,
// measured over the first decayRangeDB of the fall. The fit runs from the peak
// and stops at an abrupt note-off, because what follows a note-off is reverb,
// not string.
func EstimateDecay(s Signal) Measurement {
	if s.SampleRate <= 0 || len(s.Samples) == 0 {
		return Measurement{}
	}
	envelope := movingRMS(s.Samples, maxInt(1, int(decayEnvelopeSeconds*float64(s.SampleRate))))
	peak, peakIndex := peakOf(envelope)
	if peak < 1e-3 {
		return Measurement{}
	}
	floor := peak * math.Pow(10, -float64(decayRangeDB)/20)

	note := envelope[:decayWindowEnd(envelope, peakIndex, s.SampleRate)]
	spanDB, ok := decaySpanDB(note, peakIndex, floor)
	if !ok || spanDB < decayMinSpanDB {
		return Measurement{}
	}
	slope, fit := decaySlopeDBPerSecond(note, peakIndex, floor, s.SampleRate)
	if slope >= 0 || fit < decayMinFitR2 {
		return Measurement{}
	}
	return Measured(-slope, clamp01(fit))
}

// decayWindowEnd is where the string stops sounding: an abrupt note-off, or
// the end of the sample.
func decayWindowEnd(envelope []float64, peakIndex, sampleRate int) int {
	window := maxInt(1, int(noteOffWindowSeconds*float64(sampleRate)))
	noteOff, dropDB := sharpestDrop(envelope, peakIndex, window)
	if noteOff > peakIndex && dropDB >= noteOffMinDropDB {
		return noteOff
	}
	return len(envelope)
}

// movingRMS is the RMS of a trailing window, one value per sample.
// movingRMS is the sliding root-mean-square envelope of the samples. The sum
// is clamped at zero: adding and subtracting the squares of a long silent run
// leaves a little negative round-off, and the square root of that would turn
// the rest of the envelope into NaN.
func movingRMS(samples []float64, window int) []float64 {
	out := make([]float64, len(samples))
	sum := 0.0
	for i, value := range samples {
		sum += value * value
		if i >= window {
			sum -= samples[i-window] * samples[i-window]
		}
		out[i] = math.Sqrt(math.Max(0, sum) / float64(minInt(i+1, window)))
	}
	return out
}

// firstAtLeast returns the first index whose value reaches threshold, or -1.
func firstAtLeast(values []float64, threshold float64) int {
	for i, value := range values {
		if value >= threshold {
			return i
		}
	}
	return -1
}

// percentileSorted reads a percentile from an already sorted slice with linear
// interpolation.
func percentileSorted(sorted []float64, fraction float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	position := fraction * float64(len(sorted)-1)
	lower := int(math.Floor(position))
	upper := minInt(lower+1, len(sorted)-1)
	weight := position - float64(lower)
	return sorted[lower]*(1-weight) + sorted[upper]*weight
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
