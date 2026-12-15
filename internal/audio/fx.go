package audio

import (
	"context"
	"math"
	"sort"
)

// envelopeStepSeconds is the resolution of the amplitude envelope used for
// repeat and tail detection.
const envelopeStepSeconds = 0.001

// minRepeatGapSeconds is the shortest spacing two repeats may have; shorter
// spacings are modulation, not an echo.
const minRepeatGapSeconds = 0.05

// minRepeatDropDB is how much each repeat must fall below the previous one.
// Playing repeats and notes vary; an echo decays.
const minRepeatDropDB = 2

// minRepeatLevel is the level a repeat must still reach, relative to the dry
// note, to be counted. Lower levels cannot be told from the room, and a level
// that sits on the threshold fragments into several events as the envelope
// crosses it, so the echo structure is read from the louder repeats only.
const minRepeatLevel = 0.1

// minRepeatEvents is the shortest event train that counts as an echo: the dry
// note plus two repeats, i.e. two equal gaps. One repeat is indistinguishable
// from a second guitar playing the next note. A lot of the material this tool
// is pointed at has more than one player in it.
const minRepeatEvents = 3

// EstimateDelay finds a repeating echo as separate amplitude events, each
// quieter than the one before. A single note, a smooth decay, a tremolo or a
// phrase played at one level has no such sequence. The returned feedback is
// the level drop from one repeat to the next and the wet mix is the first
// repeat's level relative to the dry note; they are different numbers, and a
// test fixes the difference.
func EstimateDelay(s Signal) (delayMS, feedbackDB, wetMixDB Measurement) {
	envelope := envelopeLevels(s, envelopeStepSeconds)
	if len(envelope) < 100 {
		return Measurement{}, Measurement{}, Measurement{}
	}
	peak, _ := peakOf(envelope)
	if peak <= 0 {
		return Measurement{}, Measurement{}, Measurement{}
	}

	events := envelopeEvents(envelope, int(minRepeatGapSeconds/envelopeStepSeconds), minRepeatLevel*peak)
	if len(events) < minRepeatEvents || !decayingEvents(events) {
		return Measurement{}, Measurement{}, Measurement{}
	}

	spacing := repeatSpacingMS(events)
	if spacing <= 0 || spacing < minRepeatGapSeconds*1000 {
		// Events are timed at their half-level crossings, which can pull the
		// reported spacing back below the gate that kept them apart: a long
		// note's beating came back as a 33 ms "echo".
		return Measurement{}, Measurement{}, Measurement{}
	}
	delayMS = Measured(spacing, clamp01(0.5+0.25*float64(len(events)-1)))
	wetMixDB = levelDropDB(events[1].level, events[0].level)
	feedbackDB = feedbackBetweenRepeats(events)
	return delayMS, feedbackDB, wetMixDB
}

// levelDropDB is a level relative to a reference, in dB.
func levelDropDB(level, reference float64) Measurement {
	if level <= 0 || reference <= 0 {
		return Measurement{}
	}
	return Measured(20*math.Log10(level/reference), 1)
}

// feedbackBetweenRepeats averages the drop from each repeat to the next. The
// dry note is not part of the echo, so its drop to the first repeat is the wet
// mix, not the feedback.
func feedbackBetweenRepeats(events []envelopeEvent) Measurement {
	drops := make([]float64, 0, len(events)-2)
	for i := 2; i < len(events); i++ {
		drop := levelDropDB(events[i].level, events[i-1].level)
		if drop.Valid() {
			drops = append(drops, drop.Value)
		}
	}
	if len(drops) == 0 {
		return Measurement{}
	}
	return Measured(meanOf(drops), clamp01(float64(len(drops))/2))
}

// meanOf is the arithmetic mean of a non-empty slice.
func meanOf(values []float64) float64 {
	sum := 0.0
	for _, value := range values {
		sum += value
	}
	return sum / float64(len(values))
}

// envelopeEvent is one run of the envelope above the threshold: where it
// reached half of its own level, how loud it got and where the run ended.
// Spacing is measured from the half-level crossing: a fixed threshold is
// crossed earlier by a quiet event than by a loud one, which biases the gaps
// by up to a window length, while half of the event's own level is not.
type envelopeEvent struct {
	start int
	end   int
	level float64
}

// envelopeEvents returns one event per run above threshold, merging runs that
// start closer than minGap.
func envelopeEvents(envelope []float64, minGap int, threshold float64) []envelopeEvent {
	var events []envelopeEvent
	var current *envelopeEvent
	closeEvent := func() {
		if current == nil {
			return
		}
		current.start = halfLevelIndex(envelope, current.start, current.end, current.level)
		last := len(events) - 1
		switch {
		case last < 0 || current.start-events[last].start >= minGap:
			events = append(events, *current)
		case current.level > events[last].level:
			events[last].level = current.level
		}
		current = nil
	}
	for i, level := range envelope {
		if level < threshold {
			closeEvent()
			continue
		}
		if current == nil {
			current = &envelopeEvent{start: i}
		}
		current.end = i
		if level > current.level {
			current.level = level
		}
	}
	closeEvent()
	return events
}

// halfLevelIndex is the first index of a run that reaches half of the run's
// own level, or the run's start when it never does.
func halfLevelIndex(envelope []float64, start, end int, level float64) int {
	half := halfLevelIndexFor(envelope, start, end, 0.5*level)
	if half < 0 {
		return start
	}
	return half
}

func halfLevelIndexFor(envelope []float64, start, end int, threshold float64) int {
	for i := start; i <= end && i < len(envelope); i++ {
		if envelope[i] >= threshold {
			return i
		}
	}
	return -1
}

// decayingEvents reports whether every event is at least minRepeatDropDB
// quieter than the one before.
func decayingEvents(events []envelopeEvent) bool {
	for i := 1; i < len(events); i++ {
		previous, current := events[i-1].level, events[i].level
		if previous <= 0 || current <= 0 {
			return false
		}
		if 20*math.Log10(current/previous) > -minRepeatDropDB {
			return false
		}
	}
	return true
}

// repeatSpacingMS returns the median spacing between event starts in
// milliseconds, or 0 when the spacings disagree.
func repeatSpacingMS(events []envelopeEvent) float64 {
	spacings := make([]float64, 0, len(events)-1)
	for i := 1; i < len(events); i++ {
		spacings = append(spacings, float64(events[i].start-events[i-1].start)*envelopeStepSeconds*1000)
	}
	spacing := median(append([]float64(nil), spacings...))
	for _, value := range spacings {
		if math.Abs(value-spacing) > 0.15*spacing {
			return 0
		}
	}
	return spacing
}

// Reverb needs a note-off: the dry note must stop abruptly and leave a smooth
// tail. A string's own exponential decay has no such step and is not reverb.
const (
	noteOffWindowSeconds = 0.02
	// reverbStopWindowSeconds is the window the reverb's own note-off is read
	// over: a hand damps a chord over a tenth of a second while the room
	// already answers, so the twenty-millisecond step of a gate never appears.
	reverbStopWindowSeconds = 0.1
	noteOffMinDropDB        = 6
	// noteOffMinLevelShare is the quietest level a note-off can fall from: a
	// tenth of the loudest moment, 20 dB down. Without it a dip in the
	// recorder's own hiss (sharp in dB, 50 dB below any note) is the sharpest
	// stop in the take and the note's tail behind the real mute is never fitted.
	noteOffMinLevelShare = 0.1
	reverbMinSpanDB      = 15
)

// decayMinFitR2 is how clean a log-envelope fit must be before it may be
// called a decay; a tremolo, a compressor or a swell does not fit a line.
const decayMinFitR2 = 0.7

// reverbMinRT60 is the shortest decay that can be a room. The envelope runs on a
// 10 ms window, so a note-off's own step fits inside a couple of windows and
// reads as a few tens of milliseconds; no room is that short.
const reverbMinRT60 = 0.1

// EstimateReverbTail measures the decay of the note tail and the direct-to-
// reverb ratio after an abrupt note-off. The decay is the time to fall 60 dB,
// extrapolated from the fitted tail slope. A performance has gaps, not a single
// tail, so every stop that is followed by a fall is tried and the first one
// that fits is used. A sample that decays smoothly or has no stop at all has no
// reverb to measure and reports empty measurements.
func EstimateReverbTail(s Signal) (rt60, drr Measurement) {
	envelope, candidates, ok := reverbNoteOffs(s)
	if !ok {
		return Measurement{}, Measurement{}
	}
	for _, noteOff := range candidates {
		slope, fit, ok := reverbDecay(envelope, noteOff, s.SampleRate)
		if !ok {
			continue
		}
		return Measured(-60/slope, fit), reverbDRR(envelope, noteOff, fit, s.SampleRate)
	}
	return Measurement{}, Measurement{}
}

// reverbStopLimit is how many of the sharpest stops are tried. The sharpest
// drop in a performance is often followed by the next note before the tail can
// fall, so the second or third stop is the one that shows the room.
const reverbStopLimit = 6

// reverbStopWindows are the drop windows the reverb's note-offs are looked for
// over: the sharp step of a gate first, whose index is exact, then the tenth of
// a second a hand takes to damp a chord while the room already answers.
var reverbStopWindows = [2]float64{noteOffWindowSeconds, reverbStopWindowSeconds}

// reverbNoteOffs returns the stops a reverb tail can follow, the sharp ones
// first, and the envelope they were found in.
func reverbNoteOffs(s Signal) (envelope []float64, stops []int, ok bool) {
	if s.SampleRate <= 0 || len(s.Samples) == 0 {
		return nil, nil, false
	}
	window := maxInt(1, int(0.01*float64(s.SampleRate)))
	envelope = movingRMS(s.Samples, window)
	peak, _ := peakOf(envelope)
	if peak < 1e-3 {
		return nil, nil, false
	}
	for _, seconds := range reverbStopWindows {
		size := maxInt(1, int(seconds*float64(s.SampleRate)))
		stops = append(stops, dropCandidates(envelope, peak*noteOffMinLevelShare, 0, size)...)
	}
	for _, stop := range stops {
		if stop+int(0.05*float64(s.SampleRate)) >= len(envelope) {
			continue
		}
		return envelope, stops, true
	}
	return nil, nil, false
}

// dropCandidates returns up to reverbStopLimit stops, spaced by at least the
// drop window so two candidates do not describe the same event. minLevel is
// the quietest a note can be before it stops.
func dropCandidates(envelope []float64, minLevel float64, start, window int) []int {
	type candidate struct {
		index int
		drop  float64
	}
	var found []candidate
	step := maxInt(1, window/4)
	for i := start + window; i+window < len(envelope); i += step {
		before := meanRange(envelope, i-window, i)
		after := meanRange(envelope, i, i+window)
		if before < minLevel || after <= 0 {
			continue
		}
		if drop := 20 * math.Log10(before/after); drop >= noteOffMinDropDB {
			found = append(found, candidate{index: i, drop: drop})
		}
	}
	sort.Slice(found, func(a, b int) bool { return found[a].drop > found[b].drop })

	var stops []int
	for _, c := range found {
		if len(stops) >= reverbStopLimit {
			break
		}
		spaced := true
		for _, chosen := range stops {
			if absInt(c.index-chosen) < window {
				spaced = false
				break
			}
		}
		if spaced {
			stops = append(stops, c.index)
		}
	}
	return stops
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// reverbDecay fits the tail and requires it to be long and clean. The fit stops
// where the tail meets the noise floor: a recording never falls 60 dB, and
// fitting into its own floor ruins the line.
func reverbDecay(envelope []float64, noteOff int, sampleRate int) (slope, fit float64, ok bool) {
	slope, fit, end, ok := tailSlope(envelope, noteOff, sampleRate)
	if !ok || fit < decayMinFitR2 || -60/slope < reverbMinRT60 {
		return 0, 0, false
	}
	spanDB, spanOK := decaySpanDB(envelope[:end], noteOff, 0)
	if !spanOK || spanDB < reverbMinSpanDB {
		return 0, 0, false
	}
	return slope, fit, true
}

// tailMinSeconds is the shortest tail that has a rate: a stop whose fall is over
// in a few frames is the note stopping, not a tail to measure.
const tailMinSeconds = 0.5

// EstimateTailDecay measures how fast the level falls after the stop a reverb
// fit would use, in dB per second. It answers what a refused RT60 leaves open:
// a tail longer than the take, or one that wobbles too much for a straight line
// to be trusted, still has a rate — and that rate is what the room time would
// have been read from. A take with no tail behind a stop has none to give.
func EstimateTailDecay(s Signal) Measurement {
	envelope, stops, ok := reverbNoteOffs(s)
	if !ok {
		return Measurement{}
	}
	for _, stop := range stops {
		slope, fit, end, tailOK := tailSlope(envelope, stop, s.SampleRate)
		if tailOK && float64(end-stop)/float64(s.SampleRate) >= tailMinSeconds {
			return Measured(-slope, fit)
		}
	}
	return Measurement{}
}

// tailSlope fits the fall after a stop for as long as the tail stays above the
// recording's own floor, and reports where that region ends. A level that rises
// after the stop has no fall to rate.
func tailSlope(envelope []float64, noteOff, sampleRate int) (slope, fit float64, end int, ok bool) {
	end = tailEnd(envelope, noteOff, sampleRate)
	if end <= noteOff {
		return 0, 0, end, false
	}
	slope, fit = decaySlopeDBPerSecond(envelope[:end], noteOff, 0, sampleRate)
	if slope >= 0 {
		return 0, 0, end, false
	}
	return slope, fit, end, true
}

// tailEnd is where the tail meets the recording's own noise floor: the first
// smoothed window that sits within 6 dB of the quietest one in the whole take.
// A fit that runs into the floor turns a real decay into a shallow line, and a
// recording never falls the 60 dB a fixed floor would ask for.
//
// The quietest moment is the take's own and not the quietest after the stop: a
// hall longer than the take keeps its tail far above the silence the recording
// began in, and a floor taken after the stop would be a dip in the tail itself,
// which ends the fit in the first second of a ten-second decay.
//
// A floor of exactly zero is not a floor at all: a microphone never hears
// silence, so a take whose quietest window is zero was faded or gated by the
// recorder. Extrapolating sixty decibels across that ramp reads the recorder's
// gain as a long hall, so there is no tail to fit and the caller is told.
func tailEnd(envelope []float64, noteOff int, sampleRate int) int {
	step := maxInt(1, int(0.02*float64(sampleRate)))
	if noteOff < 0 || noteOff+2*step >= len(envelope) {
		return len(envelope)
	}
	floor := math.Inf(1)
	for i := 0; i+step <= len(envelope); i += step {
		floor = math.Min(floor, meanRange(envelope, i, i+step))
	}
	if floor <= 0 {
		return noteOff
	}
	for i := noteOff + step; i+step <= len(envelope); i += step {
		if meanRange(envelope, i, i+step) <= 2*floor {
			return i + step
		}
	}
	return len(envelope)
}

// tailPartialCount is how many of the tail's partials are reported. A chord
// reads back as the few notes it is made of; more is a spectrum, not a tail.
const tailPartialCount = 4

// tailPartialFrame is the Welch frame the tail's spectrum is read with: long
// enough to tell a bass note from the one a semitone above it.
const tailPartialFrame = 16384

// EstimateTailPartials reports what the tail is made of: the strongest
// frequencies of the segment after the stop a reverb fit uses, loudest first
// and relative to the loudest. A tail that is the note damped in the room reads
// back as that note's own partials; a hum or a howl reads as one frequency the
// note did not have. A take with no tail behind a stop has none to give.
func EstimateTailPartials(ctx context.Context, s Signal) ([]TailPartial, error) {
	envelope, stops, ok := reverbNoteOffs(s)
	if !ok {
		return nil, nil
	}
	for _, stop := range stops {
		_, _, end, tailOK := tailSlope(envelope, stop, s.SampleRate)
		if !tailOK || float64(end-stop)/float64(s.SampleRate) < tailMinSeconds {
			continue
		}
		spectrum, err := SpectrumOf(ctx, Signal{SampleRate: s.SampleRate, Samples: s.Samples[stop:end]}, tailPartialFrame)
		if err != nil {
			return nil, err
		}
		return tailPartialsOf(spectrum), nil
	}
	return nil, nil
}

// tailPartialFloorDB is how far below the tail's loudest bin a frequency may
// sit and still be one of its partials.
const tailPartialFloorDB = -20

// tailPartialsOf picks the partials out of a tail's spectrum, loudest first.
func tailPartialsOf(spectrum Spectrum) []TailPartial {
	if spectrum.empty() {
		return nil
	}
	var partials []TailPartial
	for bin := 1; bin < len(spectrum.PowerDB)-1; bin++ {
		level := spectrum.PowerDB[bin]
		if level <= spectrum.PowerDB[bin-1] || level < spectrum.PowerDB[bin+1] {
			continue
		}
		if level < tailPartialFloorDB {
			continue
		}
		partials = append(partials, TailPartial{Hz: spectrum.FreqHz(bin), DB: level})
	}
	sort.Slice(partials, func(a, b int) bool { return partials[a].DB > partials[b].DB })
	if len(partials) > tailPartialCount {
		partials = partials[:tailPartialCount]
	}
	return partials
}

// reverbDRR is the direct-to-tail level ratio in dB.
func reverbDRR(envelope []float64, noteOff int, fit float64, sampleRate int) Measurement {
	directLevel := meanRange(envelope, noteOff-int(0.1*float64(sampleRate)), noteOff)
	tailLevel := meanRange(envelope, noteOff, noteOff+int(0.1*float64(sampleRate)))
	if directLevel <= 0 || tailLevel <= 0 {
		return Measurement{}
	}
	return Measured(20*math.Log10(directLevel/tailLevel), fit)
}

// sharpestDrop finds the largest drop between adjacent windows after start and
// returns its position and size in dB. A gated note-off shows up here; a
// smooth decay does not.
func sharpestDrop(envelope []float64, start, window int) (int, float64) {
	step := maxInt(1, window/4)
	bestIndex, bestDrop := -1, 0.0
	for i := start + window; i+window < len(envelope); i += step {
		before := meanRange(envelope, i-window, i)
		after := meanRange(envelope, i, i+window)
		if before <= 0 || after <= 0 {
			continue
		}
		if drop := 20 * math.Log10(before/after); drop > bestDrop {
			bestIndex, bestDrop = i, drop
		}
	}
	return bestIndex, bestDrop
}

// decaySpanDB is how far the envelope falls from the note-off to the floor.
func decaySpanDB(envelope []float64, offset int, floor float64) (float64, bool) {
	last := offset
	for i := offset; i < len(envelope) && envelope[i] >= floor; i++ {
		last = i
	}
	if last <= offset || envelope[offset] <= 0 || envelope[last] <= 0 {
		return 0, false
	}
	return 20 * math.Log10(envelope[offset]/envelope[last]), true
}

// envelopeLevels samples the RMS envelope at a fixed step. Each level is the
// RMS of a window at least 20 ms long, so the waveform's own period cannot
// ripple the envelope and pass for note repeats.
func envelopeLevels(s Signal, stepSeconds float64) []float64 {
	step := int(stepSeconds * float64(s.SampleRate))
	if step <= 0 || len(s.Samples) == 0 {
		return nil
	}
	window := maxInt(step, int(0.02*float64(s.SampleRate)))
	count := len(s.Samples) / step
	levels := make([]float64, count)

	low, high := 0, minInt(window, len(s.Samples))
	sum := 0.0
	for i := 0; i < high; i++ {
		sum += s.Samples[i] * s.Samples[i]
	}
	for i := 0; i < count; i++ {
		levels[i] = math.Sqrt(math.Max(sum/float64(high-low), 0))
		nextLow := minInt(low+step, len(s.Samples))
		nextHigh := minInt(high+step, len(s.Samples))
		for k := low; k < nextLow; k++ {
			sum -= s.Samples[k] * s.Samples[k]
		}
		for k := high; k < nextHigh; k++ {
			sum += s.Samples[k] * s.Samples[k]
		}
		low, high = nextLow, nextHigh
	}
	return levels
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
