package audio

import (
	"math"
	"sort"
)

// Description is the coarse shape of a recording: where it plays, where it
// stops, what its envelope repeats at and how hot it is. It exists so a caller
// can choose a window to analyse instead of guessing, and so "is this one take
// or two players" can be answered without leaving the tool.
type Description struct {
	DurationSeconds float64      `json:"duration_seconds"`
	PeakRMS         float64      `json:"peak_rms"`
	Loudness        Loudness     `json:"loudness"`
	Timeline        []TimelineAt `json:"timeline"`
	Stops           []Stop       `json:"stops,omitempty"`
	RepeatPeaks     []RepeatPeak `json:"repeat_peaks,omitempty"`
	// Correlation and SideToMidDB describe how wide the recording is. The
	// width answers whether reading the side channel would isolate a part
	// before an analysis is spent on trying: far below 0 dB means everything
	// sits in the middle and the side channel is empty. Both stay unmeasured
	// on a mono file, and on one whose side is silent (a correlation against
	// silence has no value).
	Correlation Measurement `json:"correlation"`
	SideToMidDB Measurement `json:"side_to_mid_db"`
}

// TimelineAt is the level at one point of the coarse timeline.
type TimelineAt struct {
	AtSeconds float64 `json:"at_s"`
	LevelDB   float64 `json:"level_db"` // relative to the loudest point
}

// Stop is a run of near-silence: where the performance leaves a gap.
type Stop struct {
	AtSeconds float64 `json:"at_s"`
	LengthMS  float64 `json:"length_ms"`
}

// RepeatPeak is a lag at which the envelope repeats, i.e. a candidate note rate
// or echo spacing. It is a hint, never a measurement: two players and one
// delay look the same here, which is why only EstimateDelay reports a delay.
type RepeatPeak struct {
	LagMS    float64 `json:"lag_ms"`
	Strength float64 `json:"strength"` // normalised autocorrelation, 0-1
}

const (
	// describeStepSeconds is the resolution of the reported timeline.
	describeStepSeconds = 0.01
	// describeTimelineEvery is how many steps one timeline point covers.
	describeTimelineEvery = 10
	// describeStopLevel is the level, relative to the peak, below which a run
	// counts as a stop. It matches the delay detector's own floor.
	describeStopLevel = 0.1
	// describeMinStopMS is the shortest run of near-silence worth reporting.
	describeMinStopMS = 50
	// describeLagLowMS and describeLagHighMS bound the repeat search: faster
	// than a tremolo, slower than any delay a guitarist plays against.
	describeLagLowMS  = 100
	describeLagHighMS = 1000
	// describeMinRepeat is the autocorrelation at which a lag is reported.
	describeMinRepeat = 0.1
	// describeRepeatPeaks caps how many lags are reported.
	describeRepeatPeaks = 3
)

// Describe reports the recording's shape without measuring a tone on it.
func Describe(s Signal) Description {
	d := Description{DurationSeconds: s.Duration().Seconds(), Loudness: EstimateLoudness(s)}
	d.Correlation, d.SideToMidDB = stereoCorrelation(s)
	levels := envelopeLevels(s, describeStepSeconds)
	if len(levels) == 0 {
		return d
	}
	peak := 0.0
	for _, level := range levels {
		peak = math.Max(peak, level)
	}
	if peak <= 0 {
		return d
	}
	d.PeakRMS = peak
	d.Timeline = timeline(levels, peak)
	d.Stops = stops(levels, peak)
	d.RepeatPeaks = repeatPeaks(levels)
	return d
}

// timeline samples the level series every describeTimelineEvery steps.
func timeline(levels []float64, peak float64) []TimelineAt {
	points := make([]TimelineAt, 0, len(levels)/describeTimelineEvery+1)
	for i := 0; i < len(levels); i += describeTimelineEvery {
		points = append(points, TimelineAt{
			AtSeconds: float64(i) * describeStepSeconds,
			LevelDB:   20 * math.Log10(math.Max(levels[i], 1e-9)/peak),
		})
	}
	return points
}

// stops finds the runs of near-silence a performance leaves.
func stops(levels []float64, peak float64) []Stop {
	threshold := describeStopLevel * peak
	minSteps := int(describeMinStopMS / 1000 / describeStepSeconds)
	var found []Stop
	for i := 0; i < len(levels); i++ {
		if levels[i] >= threshold {
			continue
		}
		start := i
		for i < len(levels) && levels[i] < threshold {
			i++
		}
		if i-start >= minSteps {
			found = append(found, Stop{
				AtSeconds: float64(start) * describeStepSeconds,
				LengthMS:  float64(i-start) * describeStepSeconds * 1000,
			})
		}
	}
	return found
}

// repeatPeaks autocorrelates the envelope and returns the strongest lags. The
// envelope, not the waveform: a pitched waveform autocorrelates at its period,
// which is not what a caller is asking about.
func repeatPeaks(levels []float64) []RepeatPeak {
	mean := 0.0
	for _, level := range levels {
		mean += level
	}
	mean /= float64(len(levels))
	centred := make([]float64, len(levels))
	energy := 0.0
	for i, level := range levels {
		centred[i] = level - mean
		energy += centred[i] * centred[i]
	}
	if energy <= 0 {
		return nil
	}

	var peaks []RepeatPeak
	low := int(describeLagLowMS / 1000 / describeStepSeconds)
	high := minInt(int(describeLagHighMS/1000/describeStepSeconds), len(centred)-1)
	for lag := low + 1; lag < high; lag++ {
		strength := correlationAt(centred, lag) / energy
		if strength < describeMinRepeat {
			continue
		}
		if strength >= correlationAt(centred, lag-1)/energy && strength >= correlationAt(centred, lag+1)/energy {
			peaks = append(peaks, RepeatPeak{LagMS: float64(lag) * describeStepSeconds * 1000, Strength: strength})
		}
	}
	sort.Slice(peaks, func(a, b int) bool { return peaks[a].Strength > peaks[b].Strength })
	if len(peaks) > describeRepeatPeaks {
		peaks = peaks[:describeRepeatPeaks]
	}
	return peaks
}

// correlationAt is the unnormalised autocorrelation at one lag.
func correlationAt(centred []float64, lag int) float64 {
	sum := 0.0
	for i := 0; i+lag < len(centred); i++ {
		sum += centred[i] * centred[i+lag]
	}
	return sum
}
