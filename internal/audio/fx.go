package audio

import (
	"math"
)

// envelopeStepSeconds is the resolution of the amplitude envelope used for
// repeat and tail detection.
const envelopeStepSeconds = 0.001

// minRepeatGapSeconds is the shortest spacing two repeats may have; shorter
// spacings are modulation, not an echo.
const minRepeatGapSeconds = 0.05

// EstimateDelay finds a repeating echo as distinct peaks in the amplitude
// envelope. Consecutive repeat spacings must agree, so a single note or a
// smooth decay yields nothing. The returned feedback is the level drop from
// the first repeat to the second.
func EstimateDelay(s Signal) (delayMS, feedbackDB Measurement) {
	envelope := envelopeLevels(s, envelopeStepSeconds)
	if len(envelope) < 100 {
		return Measurement{}, Measurement{}
	}
	peak, _ := peakOf(envelope)
	if peak <= 0 {
		return Measurement{}, Measurement{}
	}

	peaks := envelopePeaks(envelope, int(minRepeatGapSeconds/envelopeStepSeconds), 0.05*peak)
	if len(peaks) < 2 {
		return Measurement{}, Measurement{}
	}

	spacing := repeatSpacingMS(peaks)
	if spacing <= 0 {
		return Measurement{}, Measurement{}
	}
	delayMS = Measured(spacing, clamp01(0.5+0.25*float64(len(peaks)-1)))

	first, second := envelope[peaks[0]], envelope[peaks[1]]
	if first > 0 && second > 0 {
		feedbackDB = Measured(20*math.Log10(second/first), 1)
	}
	return delayMS, feedbackDB
}

// repeatSpacingMS returns the median spacing between repeats in milliseconds,
// or 0 when the spacings disagree.
func repeatSpacingMS(peaks []int) float64 {
	spacings := make([]float64, 0, len(peaks)-1)
	for i := 1; i < len(peaks); i++ {
		spacings = append(spacings, float64(peaks[i]-peaks[i-1])*envelopeStepSeconds*1000)
	}
	spacing := median(append([]float64(nil), spacings...))
	for _, value := range spacings {
		if math.Abs(value-spacing) > 0.15*spacing {
			return 0
		}
	}
	return spacing
}

// EstimateReverbTail measures the decay of the note tail and the direct-to-
// reverb ratio of a note that fades out. A sample that never drops below 5%
// of its peak has no tail to measure and reports empty measurements.
func EstimateReverbTail(s Signal) (t30, drr Measurement) {
	if s.SampleRate <= 0 || len(s.Samples) == 0 {
		return Measurement{}, Measurement{}
	}
	window := maxInt(1, int(0.01*float64(s.SampleRate)))
	envelope := movingRMS(s.Samples, window)
	peak, peakIndex := peakOf(envelope)
	if peak < 1e-3 {
		return Measurement{}, Measurement{}
	}

	offset := noteOffset(envelope, peakIndex, 0.05*peak)
	if offset < 0 || offset+int(0.05*float64(s.SampleRate)) >= len(envelope) {
		return Measurement{}, Measurement{}
	}

	slope, confidence := decaySlopeDBPerSecond(envelope, offset, peak*1e-3, s.SampleRate)
	if slope >= 0 {
		return Measurement{}, Measurement{}
	}
	t30 = Measured(-60/slope, clamp01(confidence))

	directLevel := meanRange(envelope, offset-int(0.1*float64(s.SampleRate)), offset)
	tailLevel := meanRange(envelope, offset, offset+int(0.1*float64(s.SampleRate)))
	if directLevel > 0 && tailLevel > 0 {
		drr = Measured(20*math.Log10(directLevel/tailLevel), clamp01(confidence))
	}
	return t30, drr
}

// envelopeLevels samples the RMS envelope at a fixed step.
func envelopeLevels(s Signal, stepSeconds float64) []float64 {
	step := int(stepSeconds * float64(s.SampleRate))
	if step <= 0 {
		return nil
	}
	count := len(s.Samples) / step
	levels := make([]float64, count)
	for i := 0; i < count; i++ {
		levels[i] = rms(s.Samples[i*step : (i+1)*step])
	}
	return levels
}

// envelopePeaks returns local maxima at least minGap apart, dropping peaks that
// sit on the same plateau as the previous one.
func envelopePeaks(envelope []float64, minGap int, floor float64) []int {
	var peaks []int
	for i := 1; i+1 < len(envelope); i++ {
		if envelope[i] < floor || envelope[i] < envelope[i-1] || envelope[i] <= envelope[i+1] {
			continue
		}
		if len(peaks) == 0 {
			peaks = append(peaks, i)
			continue
		}
		previous := peaks[len(peaks)-1]
		if i-previous < minGap {
			if envelope[i] > envelope[previous] {
				peaks[len(peaks)-1] = i
			}
			continue
		}
		if valleyDepth(envelope, previous, i) > 0.8*math.Min(envelope[previous], envelope[i]) {
			continue
		}
		peaks = append(peaks, i)
	}
	return peaks
}

// valleyDepth is the lowest envelope value strictly between two peaks.
func valleyDepth(envelope []float64, from, to int) float64 {
	depth := math.Inf(1)
	for i := from + 1; i < to; i++ {
		depth = math.Min(depth, envelope[i])
	}
	return depth
}

// noteOffset is the first index after the peak where the envelope drops below
// threshold, or -1.
func noteOffset(envelope []float64, peakIndex int, threshold float64) int {
	for i := peakIndex; i < len(envelope); i++ {
		if envelope[i] < threshold {
			return i
		}
	}
	return -1
}

// decaySlopeDBPerSecond fits the log envelope from offset down to floor and
// returns the slope with the fit's R-squared.
func decaySlopeDBPerSecond(envelope []float64, offset int, floor float64, sampleRate int) (float64, float64) {
	var count, sumX, sumY, sumXX, sumXY float64
	for i := offset; i < len(envelope) && envelope[i] >= floor; i++ {
		x := float64(i-offset) / float64(sampleRate)
		y := 20 * math.Log10(envelope[i]+1e-20)
		count++
		sumX += x
		sumY += y
		sumXX += x * x
		sumXY += x * y
	}
	denominator := count*sumXX - sumX*sumX
	if count < 2 || denominator == 0 {
		return 0, 0
	}
	slope := (count*sumXY - sumX*sumY) / denominator
	intercept := (sumY - slope*sumX) / count

	meanY := sumY / count
	residual, total := 0.0, 0.0
	for i := offset; i < len(envelope) && envelope[i] >= floor; i++ {
		x := float64(i-offset) / float64(sampleRate)
		y := 20 * math.Log10(envelope[i]+1e-20)
		residual += (y - (intercept + slope*x)) * (y - (intercept + slope*x))
		total += (y - meanY) * (y - meanY)
	}
	if total == 0 {
		return slope, 0
	}
	return slope, 1 - residual/total
}

// peakOf returns the largest value and its index.
func peakOf(values []float64) (float64, int) {
	peak, index := 0.0, 0
	for i, value := range values {
		if value > peak {
			peak, index = value, i
		}
	}
	return peak, index
}

// meanRange is the mean of a clamped index range.
func meanRange(values []float64, low, high int) float64 {
	low = maxInt(0, low)
	high = minInt(len(values), high)
	if low >= high {
		return 0
	}
	sum := 0.0
	for _, value := range values[low:high] {
		sum += value
	}
	return sum / float64(high-low)
}
