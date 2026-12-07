package audio

import (
	"math"
	"sort"
)

// Reverb under continuous playing
//
// The tail fit in fx.go reads one note-off and follows the decay down to the
// recording's quietest moment. That works on a DI and fails on a performance:
// when the instrument never stops, the quietest moment is the instrument, the
// fit is cut off within 40 ms, and the span a 60 dB slope needs never appears.
//
// A fretted note stops fast; what fills the gap before the next note is the
// room. So the reverb is read from the gaps instead: every peak of the envelope
// is followed down through its own decay, those decays are pooled, and the
// median slope is the room. A dry performance has no such slopes - its level
// falls to the floor of the performance itself - and stays unmeasured.

const (
	// valleySmoothSeconds smooths the envelope so single-sample ripple cannot
	// look like a decay.
	valleySmoothSeconds = 0.02
	// valleyMinSpanDB is how much a gap must fall before its slope is a decay
	// rather than the tail of a pick.
	valleyMinSpanDB = 8
	// valleyMinSeconds is the shortest gap that can hold a decay.
	valleyMinSeconds = 0.05
	// valleyMaxSeconds bounds how long one decay is followed: a room longer
	// than this is a pad, not a reverb, and the next note arrives first.
	valleyMaxSeconds = 0.6
	// valleyRiseDB is how far the level must rise before the decay is over.
	valleyRiseDB = 2
	// valleyMinCount is the fewest decays a median needs to mean anything.
	valleyMinCount = 4
	// peakProminenceDB is how far a note must stand above the lowest level
	// around it before it counts as a note rather than envelope ripple.
	peakProminenceDB = 6
)

// EstimateReverbFromValleys returns the room time read from the decays between
// notes, and how many decays it pooled.
func EstimateReverbFromValleys(s Signal) (Measurement, int) {
	if s.SampleRate <= 0 || len(s.Samples) == 0 {
		return Measurement{}, 0
	}
	envelope := smoothedEnvelope(s)
	frameRate := float64(s.SampleRate)
	floor := percentile(append([]float64(nil), envelope...), 0.05)

	slopes := make([]float64, 0, 32)
	for _, peak := range envelopePeaks(envelope, frameRate) {
		if slope, ok := gapSlope(envelope, peak, floor, frameRate); ok {
			slopes = append(slopes, slope)
		}
	}
	if len(slopes) < valleyMinCount {
		return Measurement{}, len(slopes)
	}
	sort.Float64s(slopes)
	rt60 := -60 / slopes[len(slopes)/2]
	if rt60 <= 0 || math.IsInf(rt60, 0) {
		return Measurement{}, len(slopes)
	}
	return Measured(rt60, clamp01(float64(len(slopes))/float64(4*valleyMinCount))), len(slopes)
}

// smoothedEnvelope is the level of the signal in overlapping windows, smooth
// enough that its slopes are the signal's rather than the window's.
func smoothedEnvelope(s Signal) []float64 {
	step := maxInt(1, int(0.01*float64(s.SampleRate)))
	raw := movingRMS(s.Samples, step)
	smooth := maxInt(1, int(valleySmoothSeconds*float64(s.SampleRate)))
	return movingRMS(raw, smooth)
}

// envelopePeaks is every local maximum that stands clear of the recording's own
// peaks, which is where a note starts.
func envelopePeaks(envelope []float64, frameRate float64) []int {
	peak, _ := peakOf(envelope)
	if peak <= 0 {
		return nil
	}
	// A note is a peak that stands at least peakProminenceDB above the lowest
	// level within its own window. Without that, the envelope's own ripple reads
	// as a note every few tens of milliseconds and the gaps vanish.
	radius := maxInt(1, int(0.04*frameRate))
	var peaks []int
	for i := radius; i+radius < len(envelope); i++ {
		if !isNotePeak(envelope, i, radius, peak) {
			continue
		}
		if len(peaks) > 0 && i-peaks[len(peaks)-1] < radius {
			continue
		}
		peaks = append(peaks, i)
	}
	return peaks
}

// isNotePeak reports whether one index is a note: a local maximum that stands
// peakProminenceDB above the lowest level in its own window. Without that, the
// envelope's own ripple reads as a note every few tens of milliseconds and the
// gaps vanish.
func isNotePeak(envelope []float64, i, radius int, peak float64) bool {
	if envelope[i] < 0.3*peak || envelope[i] < envelope[i-1] || envelope[i] < envelope[i+1] {
		return false
	}
	low := windowLow(envelope, i-radius, i+radius)
	return low > 0 && 20*math.Log10(envelope[i]/low) >= peakProminenceDB
}

// gapSlope fits the fall from one peak to the floor of its own gap. The fit ends
// where the level rises again (the next note), where the tail is longer than a
// room can be, or where the recording's own floor is reached.
func gapSlope(envelope []float64, peak int, floor, frameRate float64) (float64, bool) {
	start := peak
	for start < len(envelope) && envelope[start] > envelope[peak] {
		start++
	}
	end, low := gapEnd(envelope, start, floor, frameRate)
	if end <= start || float64(end-start) < valleyMinSeconds*frameRate {
		return 0, false
	}
	span := 20 * math.Log10(envelope[start]/low)
	if span < valleyMinSpanDB {
		return 0, false
	}
	slope, fit := decaySlopeDBPerSecond(envelope[:end], start, 0, int(frameRate))
	if fit < decayMinFitR2 || slope >= 0 {
		return 0, false
	}
	return slope, true
}

// gapEnd follows one decay: it stops at the recording's own floor, where the
// level rises again (the next note), or when a room would already be longer
// than a room.
func gapEnd(envelope []float64, start int, floor, frameRate float64) (end int, low float64) {
	low = envelope[start]
	rise := low * math.Pow(10, valleyRiseDB/20)
	for end = start; end < len(envelope) && float64(end-start) < valleyMaxSeconds*frameRate; end++ {
		level := envelope[end]
		if level <= floor || level > rise {
			break
		}
		low = math.Min(low, level)
	}
	return end, low
}

// windowLow is the lowest level between two indices, inclusive.
func windowLow(envelope []float64, from, to int) float64 {
	low := math.Inf(1)
	for i := maxInt(0, from); i <= to && i < len(envelope); i++ {
		low = math.Min(low, envelope[i])
	}
	return low
}

// percentile is the value below which the given share of the samples sits.
func percentile(values []float64, share float64) float64 {
	positive := values[:0]
	for _, v := range values {
		if v > 0 {
			positive = append(positive, v)
		}
	}
	if len(positive) == 0 {
		return 0
	}
	sort.Float64s(positive)
	index := int(share * float64(len(positive)))
	if index >= len(positive) {
		index = len(positive) - 1
	}
	return positive[index]
}

// EstimateReverbFromBed reads the room from what fills the gaps: how far the
// level between notes sits below the notes, and how often the notes arrive.
//
// When notes come faster than the room decays, the room is never seen as a
// slope - the next note arrives first - but the level it holds between them is
// a direct function of its decay rate: a bed that sits D dB down T seconds
// after each note is decaying at D/T dB per second. The model is stated here
// because it is a model: it assumes the gaps carry the previous note's tail and
// nothing else. The caller can say which method produced the number.
const (
	// bedMaxDropDB is the drop a gap may show before it is silence rather than
	// a room: a dry take falls to its floor and says nothing about a room.
	bedMaxDropDB = 30
	// bedMinDropDB is the drop below which the gaps are not clearly lower than
	// the notes, so no ratio can be read.
	bedMinDropDB = 4
)

// EstimateReverbFromBed returns the room time implied by the gap bed and the
// note spacing, with the number of gaps it read.
func EstimateReverbFromBed(s Signal) (Measurement, int) {
	if s.SampleRate <= 0 || len(s.Samples) == 0 {
		return Measurement{}, 0
	}
	envelope := smoothedEnvelope(s)
	peaks := envelopePeaks(envelope, float64(s.SampleRate))
	if len(peaks) < valleyMinCount {
		return Measurement{}, len(peaks)
	}

	drop, spacingSamples := bedDropAndSpacing(envelope, peaks)
	spacing := spacingSamples / float64(s.SampleRate)
	if spacing <= 0 || drop < bedMinDropDB || drop > bedMaxDropDB {
		return Measurement{}, len(peaks)
	}
	rt60 := 60 * spacing / drop
	if rt60 <= 0 {
		return Measurement{}, len(peaks)
	}
	return Measured(rt60, clamp01(float64(len(peaks))/float64(4*valleyMinCount))), len(peaks)
}

// bedDropAndSpacing is how far the gaps sit below the notes, in dB, and the
// median spacing between notes, in samples.
func bedDropAndSpacing(envelope []float64, peaks []int) (dropDB, spacingSamples float64) {
	if len(peaks) < 2 {
		return 0, 0
	}
	bed, top := medianGapAndNote(envelope, peaks)
	if !readableRatio(bed, top) {
		return 0, 0
	}
	return 20 * math.Log10(top/bed), medianSpacing(peaks)
}

// readableRatio reports whether two levels can be compared as a dB ratio.
func readableRatio(bed, top float64) bool {
	return bed > 0 && top > 0 && !math.IsInf(bed, 1)
}

// medianSpacing is the middle distance between one note and the next.
func medianSpacing(peaks []int) float64 {
	spacings := make([]float64, 0, len(peaks)-1)
	for i := 1; i < len(peaks); i++ {
		spacings = append(spacings, float64(peaks[i]-peaks[i-1]))
	}
	sort.Float64s(spacings)
	return spacings[len(spacings)/2]
}

// medianGapAndNote is the middle level of the gaps and of the notes around them.
func medianGapAndNote(envelope []float64, peaks []int) (bed, top float64) {
	beds := make([]float64, 0, len(peaks))
	tops := make([]float64, 0, len(peaks))
	for i := 0; i+1 < len(peaks); i++ {
		low := windowLow(envelope, peaks[i], peaks[i+1])
		if !readableRatio(low, envelope[peaks[i]]) {
			continue
		}
		beds = append(beds, low)
		tops = append(tops, envelope[peaks[i]])
	}
	if len(beds) == 0 {
		return 0, 0
	}
	sort.Float64s(beds)
	sort.Float64s(tops)
	return beds[len(beds)/2], tops[len(tops)/2]
}

// The two routes to a room time, named so a profile can say which one spoke.
const (
	// reverbMethodTail is a modelled decay fitted after a note-off.
	reverbMethodTail = "tail"
	// reverbMethodEDC is a decay integrated backwards, Schroeder's curve.
	reverbMethodEDC = "schroeder edc"
	// reverbMethodBed is the level between notes and the note spacing.
	reverbMethodBed = "gap bed"
)
