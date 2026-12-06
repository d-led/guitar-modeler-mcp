package audio

import (
	"math"
	"sort"
)

// Loudness is the delivery level of a recording, in the units a streaming
// service and a mastering chain use: integrated loudness in LUFS, true peak in
// dBTP, the loudest short-term window and the loudness range in LU.
//
// Every number here is absolute against digital full scale, while the rest of
// the profile is a ratio or a difference. So they answer "how hot is this
// take, and will it clip once normalised", not "how does it sound": none of
// them belongs in a preset, and IntegratedLUFS in particular must never be
// read as an amp gain setting.
//
// A mono file counts as one channel, so it reads about 3 LU below the same
// signal folded into two identical channels. That is the standard, not an
// error: the number is only comparable to another measurement made the same
// way.
type Loudness struct {
	IntegratedLUFS   Measurement `json:"integrated_lufs"`
	TruePeakDBTP     Measurement `json:"true_peak_dbtp"`
	ShortTermMaxLUFS Measurement `json:"short_term_max_lufs"`
	RangeLU          Measurement `json:"range_lu"`
}

const (
	// loudnessBlockSeconds and loudnessHopSeconds are the EBU R128 gating
	// block: 400 ms long and 75 % overlapped.
	loudnessBlockSeconds = 0.4
	loudnessHopSeconds   = 0.1
	// shortTermSeconds is the window of short-term loudness, which the
	// short-term maximum and the loudness range read.
	shortTermSeconds = 3.0
	// loudnessOffset is the BS.1770 calibration term added to the weighted
	// sum of the channels' mean squares.
	loudnessOffset = -0.691
	// absoluteGateLUFS drops blocks below this level before anything is
	// averaged, so digital silence cannot pull a mean down.
	absoluteGateLUFS = -70
	// relativeGateLU drops blocks this far below the mean of the blocks that
	// passed the absolute gate, which keeps pauses out of the integrated
	// loudness.
	relativeGateLU = -10
	// rangeGateLU is the relative gate the loudness range uses instead.
	rangeGateLU = -20
	// rangeLowFraction and rangeHighFraction are the percentiles of the gated
	// short-term loudness the range spans (EBU Tech 3342).
	rangeLowFraction  = 0.10
	rangeHighFraction = 0.95
)

// EstimateLoudness measures a recording's delivery level. A signal shorter
// than one gating block, or one that never leaves digital silence, reports
// nothing: every number here averages gated blocks.
func EstimateLoudness(s Signal) Loudness {
	if s.SampleRate <= 0 || len(s.Samples) == 0 {
		return Loudness{}
	}
	weighted := kWeighted(s)
	integrated, ok := gatedLoudness(loudnessBlocks(weighted, s.SampleRate, loudnessBlockSeconds), relativeGateLU)
	if !ok {
		return Loudness{}
	}
	measured := Loudness{
		IntegratedLUFS: Measured(integrated, 1),
		TruePeakDBTP:   truePeakMeasurement(s),
	}
	shortTerm := loudnessBlocks(weighted, s.SampleRate, shortTermSeconds)
	if len(shortTerm) == 0 {
		return measured
	}
	measured.ShortTermMaxLUFS = Measured(loudestBlock(shortTerm), 1)
	if spread, ok := loudnessRange(shortTerm); ok {
		measured.RangeLU = Measured(spread, 1)
	}
	return measured
}

// kWeighted applies the BS.1770-4 pre-filter to every channel that carries
// audio. A stereo file keeps its two sides: their powers are summed with equal
// weight, which is why a dual-mono file reads 3 LU hotter than the same
// content in one channel.
func kWeighted(s Signal) [][]float64 {
	channels := s.channels()
	weighted := make([][]float64, len(channels))
	filter := kWeightingFilter(float64(s.SampleRate))
	for i, channel := range channels {
		weighted[i] = filter.apply(channel)
	}
	return weighted
}

// channels returns the channels the loudness standard weights: the two sides
// of a stereo file, otherwise the mono mix.
func (s Signal) channels() [][]float64 {
	if len(s.Left) > 0 && len(s.Left) == len(s.Right) {
		return [][]float64{s.Left, s.Right}
	}
	return [][]float64{s.Samples}
}

// biquad is one second-order section, normalised to a0 = 1.
type biquad struct{ b0, b1, b2, a1, a2 float64 }

// apply filters a channel in transposed direct form II.
func (f biquad) apply(samples []float64) []float64 {
	out := make([]float64, len(samples))
	var z1, z2 float64
	for i, x := range samples {
		y := f.b0*x + z1
		z1 = f.b1*x - f.a1*y + z2
		z2 = f.b2*x - f.a2*y
		out[i] = y
	}
	return out
}

// kWeighting is the two cascaded sections of the BS.1770-4 pre-filter.
type kWeighting struct{ shelf, highPass biquad }

// apply runs the shelf and then the high-pass, the order the standard fixes.
func (k kWeighting) apply(samples []float64) []float64 {
	return k.highPass.apply(k.shelf.apply(samples))
}

// kWeightingFilter builds the standard's pre-filter at a sample rate. The
// BS.1770 table is tabulated for 48 kHz, but the analogue prototypes behind it
// are rate-independent, so the filter is derived for whatever rate the file
// uses. At 48 kHz this reproduces the table.
func kWeightingFilter(sampleRate float64) kWeighting {
	return kWeighting{shelf: highShelfStage(sampleRate), highPass: highPassStage(sampleRate)}
}

const (
	// shelfF0Hz, shelfGainDB and shelfQ are the prototype of stage one: a
	// high shelf that lifts the presence range.
	shelfF0Hz   = 1681.974450955533
	shelfGainDB = 3.999843853973347
	shelfQ      = 0.7071752369554196
	// highPassF0Hz and highPassQ are the prototype of stage two: a high-pass
	// that removes the sub-audio content a speaker cannot reproduce.
	highPassF0Hz = 38.13547087602444
	highPassQ    = 0.5003270373238773
	// shelfVbExponent places the shelf's mid-band gain halfway up its slope,
	// as the standard's prototype does.
	shelfVbExponent = 0.4996667741545416
)

// highShelfStage is stage one of the pre-filter.
func highShelfStage(sampleRate float64) biquad {
	k := math.Tan(math.Pi * shelfF0Hz / sampleRate)
	vh := math.Pow(10, shelfGainDB/20)
	vb := math.Pow(vh, shelfVbExponent)
	a0 := 1 + k/shelfQ + k*k
	return biquad{
		b0: (vh + vb*k/shelfQ + k*k) / a0,
		b1: 2 * (k*k - vh) / a0,
		b2: (vh - vb*k/shelfQ + k*k) / a0,
		a1: 2 * (k*k - 1) / a0,
		a2: (1 - k/shelfQ + k*k) / a0,
	}
}

// highPassStage is stage two of the pre-filter. Its numerator stays
// unnormalised, as in the standard's table.
func highPassStage(sampleRate float64) biquad {
	k := math.Tan(math.Pi * highPassF0Hz / sampleRate)
	a0 := 1 + k/highPassQ + k*k
	return biquad{
		b0: 1,
		b1: -2,
		b2: 1,
		a1: 2 * (k*k - 1) / a0,
		a2: (1 - k/highPassQ + k*k) / a0,
	}
}

// loudnessBlocks is the mean square of the weighted channels over every
// overlapping window, summed across channels with the standard's unit weight.
// It returns powers rather than loudness because gating averages powers: the
// mean of decibels is not the loudness of the mean.
func loudnessBlocks(weighted [][]float64, sampleRate int, windowSeconds float64) []float64 {
	window := int(windowSeconds * float64(sampleRate))
	hop := int(loudnessHopSeconds * float64(sampleRate))
	if len(weighted) == 0 || window <= 0 || hop <= 0 || len(weighted[0]) < window {
		return nil
	}
	powers := make([]float64, (len(weighted[0])-window)/hop+1)
	for i := range powers {
		powers[i] = channelPowerAt(weighted, i*hop, window)
	}
	return powers
}

// channelPowerAt is the weighted sum of the channel mean squares over one
// window.
func channelPowerAt(channels [][]float64, start, length int) float64 {
	power := 0.0
	for _, channel := range channels {
		power += meanSquare(channel[start : start+length])
	}
	return power
}

// meanSquare is the average of the squared samples, the power BS.1770 gates.
func meanSquare(samples []float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range samples {
		sum += v * v
	}
	return sum / float64(len(samples))
}

// blockLoudness is the standard's loudness of one block power, in LUFS.
func blockLoudness(power float64) float64 {
	if power <= 0 {
		return math.Inf(-1)
	}
	return loudnessOffset + 10*math.Log10(power)
}

// gatedLoudness is the integrated loudness: the mean power of the blocks above
// the absolute gate, then of those above a gate relativeGate below that mean.
// It reports false when nothing survives, which is a silent or too-short
// sample.
func gatedLoudness(powers []float64, relativeGate float64) (float64, bool) {
	passed := gateAbove(powers, absoluteGateLUFS)
	if len(passed) == 0 {
		return 0, false
	}
	passed = gateAbove(passed, blockLoudness(meanPower(passed))+relativeGate)
	if len(passed) == 0 {
		return 0, false
	}
	return blockLoudness(meanPower(passed)), true
}

// gateAbove keeps the block powers whose loudness exceeds a threshold.
func gateAbove(powers []float64, thresholdLUFS float64) []float64 {
	kept := make([]float64, 0, len(powers))
	for _, power := range powers {
		if blockLoudness(power) > thresholdLUFS {
			kept = append(kept, power)
		}
	}
	return kept
}

// meanPower is the arithmetic mean of block powers.
func meanPower(powers []float64) float64 {
	sum := 0.0
	for _, power := range powers {
		sum += power
	}
	return sum / float64(len(powers))
}

// loudestBlock is the largest block loudness, in LUFS.
func loudestBlock(powers []float64) float64 {
	loudest := math.Inf(-1)
	for _, power := range powers {
		loudest = math.Max(loudest, blockLoudness(power))
	}
	return loudest
}

// loudnessRange is the EBU Tech 3342 range of the short-term loudness in LU:
// the 10th to 95th percentile after the absolute gate and a relative gate
// rangeGateLU below the gated mean.
func loudnessRange(powers []float64) (float64, bool) {
	passed := gateAbove(powers, absoluteGateLUFS)
	if len(passed) == 0 {
		return 0, false
	}
	passed = gateAbove(passed, blockLoudness(meanPower(passed))+rangeGateLU)
	if len(passed) < 2 {
		return 0, false
	}
	values := make([]float64, len(passed))
	for i, power := range passed {
		values[i] = blockLoudness(power)
	}
	sort.Float64s(values)
	return percentileSorted(values, rangeHighFraction) - percentileSorted(values, rangeLowFraction), true
}

const (
	// truePeakOversample is the interpolation factor BS.1770-4 asks for when
	// estimating a peak that the sample grid cannot show.
	truePeakOversample = 4
	// truePeakHalfTaps is the interpolator's reach on each side of a sample.
	truePeakHalfTaps = 8
)

// truePeakMeasurement is the highest peak the signal reaches between samples,
// in dBTP, over all channels.
func truePeakMeasurement(s Signal) Measurement {
	peak := 0.0
	for _, channel := range s.channels() {
		peak = math.Max(peak, truePeak(channel))
	}
	if peak <= 0 {
		return Measurement{}
	}
	return Measured(20*math.Log10(peak), 1)
}

// truePeak oversamples a channel with a windowed-sinc interpolator and returns
// the largest magnitude it reaches. Only local maxima of the sample series are
// interpolated: a peak between samples sits where the samples bracket it, so
// that is where an inter-sample overshoot can appear, and it costs a fraction
// of a full oversampled pass over a long take.
func truePeak(samples []float64) float64 {
	peak := 0.0
	for _, sample := range samples {
		peak = math.Max(peak, math.Abs(sample))
	}
	phases := truePeakPhases()
	for i := range samples {
		if !localMaximum(samples, i) {
			continue
		}
		for _, phase := range phases {
			peak = math.Max(peak, math.Abs(interpolateAt(samples, i, phase)))
		}
	}
	return peak
}

// localMaximum reports whether a sample is at least as large as its
// neighbours, which is where a sub-sample peak can hide.
func localMaximum(samples []float64, i int) bool {
	magnitude := math.Abs(samples[i])
	previous, next := magnitude, magnitude
	if i > 0 {
		previous = math.Abs(samples[i-1])
	}
	if i+1 < len(samples) {
		next = math.Abs(samples[i+1])
	}
	return magnitude >= previous && magnitude >= next
}

// interpolateAt is the band-limited value of the channel at the phase after
// sample index. Samples past either end are held, so the filter's unity gain
// survives the edges.
func interpolateAt(samples []float64, index int, phase []float64) float64 {
	value := 0.0
	for tap, coefficient := range phase {
		value += coefficient * samples[clampIndex(index+truePeakHalfTaps-tap, len(samples))]
	}
	return value
}

// truePeakPhases is the interpolator's coefficients, one set per sub-sample
// phase. Phase zero is the sample grid itself and is left out: the sample peak
// is already known.
func truePeakPhases() [][]float64 {
	phases := make([][]float64, truePeakOversample-1)
	for phase := 1; phase < truePeakOversample; phase++ {
		phases[phase-1] = interpolatorPhase(float64(phase) / truePeakOversample)
	}
	return phases
}

// interpolatorPhase is one phase of a Blackman-windowed sinc, normalised so a
// constant signal interpolates to itself.
func interpolatorPhase(offset float64) []float64 {
	phase := make([]float64, 2*truePeakHalfTaps)
	total := 0.0
	for tap := range phase {
		distance := offset - float64(tap-truePeakHalfTaps)
		phase[tap] = sinc(distance) * blackman(distance/truePeakHalfTaps)
		total += phase[tap]
	}
	for tap := range phase {
		phase[tap] /= total
	}
	return phase
}

// sinc is sin(pi x)/(pi x), the interpolation kernel that leaves the sample
// grid untouched.
func sinc(x float64) float64 {
	if x == 0 {
		return 1
	}
	return math.Sin(math.Pi*x) / (math.Pi * x)
}

// blackman tapers the kernel to zero at the edge of its reach so the
// truncation does not ring.
func blackman(x float64) float64 {
	if math.Abs(x) >= 1 {
		return 0
	}
	return 0.42 + 0.5*math.Cos(math.Pi*x) + 0.08*math.Cos(2*math.Pi*x)
}

// clampIndex holds an index inside the slice.
func clampIndex(index, length int) int {
	switch {
	case index < 0:
		return 0
	case index >= length:
		return length - 1
	default:
		return index
	}
}
