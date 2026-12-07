package audio

import (
	"math"
)

// Schroeder energy decay curve
//
// A tail does not have to be fitted sample by sample on a level that wobbles:
// integrating the energy backwards from the end of a decay gives a curve that
// only falls, and its slope over any 30 dB window is the room's rate. That is
// what makes T30 usable where a straight line fit over a raw envelope is not:
// the piano/pick ripple is averaged out by the integration, and the fit is
// taken between two levels of the curve rather than to the recording's floor.

const (
	// edcStepSeconds is the resolution of the energy decay curve. 10 ms holds
	// the curve smooth over a room as short as a small room.
	edcStepSeconds = 0.01
	// edcHighDB and edcLowDB are the levels T30 is measured between. 5 dB below
	// the start skips the direct sound; 35 dB below is past the point where a
	// real recording's noise floor starts to flatten the curve.
	edcHighDB = 5.0
	edcLowDB  = 35.0
	// edcMinSpanDB is how much of the curve must actually fall inside the
	// segment before a slope means anything: a gap shorter than the room shows
	// a shallower window than T30 needs, and its slope is not the room's.
	edcMinSpanDB = 20.0
	// edcMaxSeconds bounds one decay. A room longer than this is heard as a
	// pad, and the next note has arrived.
	edcMaxSeconds = 2.5
)

// EstimateReverbEDC reads T30 from the decay after every note the take plays and
// returns the median room time and how many decays it fitted.
//
// The decay of one note is the segment from its onset to the next one: a slice
// that holds no new attack, so its energy falls as the room lets it. The
// integration then removes the note's own ripple, which is what a straight fit
// on the raw envelope trips over.
func EstimateReverbEDC(s Signal) (Measurement, int) {
	if s.SampleRate <= 0 || len(s.Samples) == 0 {
		return Measurement{}, 0
	}
	step := maxInt(1, int(edcStepSeconds*float64(s.SampleRate)))
	frames := meanFrames(s.Samples, step)
	frameRate := float64(s.SampleRate) / float64(step)
	peaks := envelopePeaks(frames, frameRate)

	var rt60s []float64
	for i := 0; i+1 < len(peaks); i++ {
		if rt60, ok := decayBetween(frames, peaks[i], peaks[i+1], frameRate); ok {
			rt60s = append(rt60s, rt60)
		}
	}
	if len(rt60s) < 2 {
		return Measurement{}, len(rt60s)
	}
	return Measured(medianOf(rt60s), clamp01(float64(len(rt60s))/4)), len(rt60s)
}

// meanFrames is the level of each block of samples, one value per step.
func meanFrames(samples []float64, step int) []float64 {
	frames := make([]float64, 0, len(samples)/step+1)
	for from := 0; from+step <= len(samples); from += step {
		sum := 0.0
		for _, sample := range samples[from : from+step] {
			sum += sample * sample
		}
		frames = append(frames, math.Sqrt(sum/float64(step)))
	}
	return frames
}

// decayBetween fits T30 to one note's decay: the segment between this onset and
// the next, where the energy curve must fall the 30 dB T30 is measured over.
func decayBetween(frames []float64, from, to int, frameRate float64) (float64, bool) {
	if to <= from+2 || float64(to-from) > edcMaxSeconds*frameRate {
		return 0, false
	}
	curve := energyDecayCurve(frames[from:to])
	high, highOK := curveIndex(curve, -edcHighDB)
	low, lowOK := curveIndex(curve, -edcLowDB)
	if !highOK || !lowOK || low <= high {
		return 0, false
	}
	if curve[low]-curve[high] > -edcMinSpanDB {
		return 0, false
	}
	// T30 spans 30 dB between the two points, and RT60 is twice that.
	return 2 * float64(low-high) / frameRate, true
}

// energyDecayCurve is Schroeder's backward integration, in dB relative to the
// segment's total energy.
func energyDecayCurve(levels []float64) []float64 {
	curve := make([]float64, len(levels))
	total := 0.0
	for _, level := range levels {
		total += level * level
	}
	if total <= 0 {
		return curve
	}
	remaining := total
	for i := range levels {
		curve[i] = 10 * math.Log10(remaining/total+1e-12)
		remaining -= levels[i] * levels[i]
	}
	return curve
}

// curveIndex is the first index where the curve is at or below a level.
func curveIndex(curve []float64, level float64) (int, bool) {
	for i, value := range curve {
		if value <= level {
			return i, true
		}
	}
	return 0, false
}
