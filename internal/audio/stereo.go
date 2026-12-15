package audio

import (
	"context"
	"math"
)

// stereoBandEdgesHz split the band width report into low, mid and high.
var stereoBandEdgesHz = [2]float64{250, 2000}

// EstimateStereo measures the stereo image: channel correlation, broadband
// side-to-mid width, and the width of three bands, so a centred bass and wide
// guitars can be told apart. A mono source reports empty measurements for all
// of them.
func EstimateStereo(ctx context.Context, s Signal, frameLen int) (Stereo, error) {
	if len(s.Left) == 0 || len(s.Left) != len(s.Right) {
		return Stereo{}, nil
	}
	correlation, width := stereoCorrelation(s)
	bands, err := stereoBandWidths(ctx, s, frameLen)
	if err != nil {
		return Stereo{}, err
	}
	return Stereo{
		Correlation: correlation,
		WidthDB:     width,
		LowWidthDB:  bands[0],
		MidWidthDB:  bands[1],
		HighWidthDB: bands[2],
		Windows:     correlationWindows(s),
	}, nil
}

// stereoWindowSeconds is the length of one step of the correlation walk.
const stereoWindowSeconds = 1

// correlationWindows walks the channel correlation across the take, one second
// at a time: one number for the whole file cannot tell a mono chord from the
// wide tail behind it.
func correlationWindows(s Signal) []WindowCorrelation {
	size := stereoWindowSeconds * s.SampleRate
	if size <= 0 || len(s.Left) < size {
		return nil
	}
	windows := make([]WindowCorrelation, 0, len(s.Left)/size)
	for start := 0; start+size <= len(s.Left); start += size {
		correlation, _ := stereoCorrelation(Signal{
			SampleRate: s.SampleRate,
			Left:       s.Left[start : start+size],
			Right:      s.Right[start : start+size],
		})
		windows = append(windows, WindowCorrelation{
			AtSeconds:   float64(start) / float64(s.SampleRate),
			Correlation: correlation,
		})
	}
	return windows
}

// stereoCorrelation is the channel correlation and the broadband width.
func stereoCorrelation(s Signal) (correlation, widthDB Measurement) {
	var sumLR, sumLL, sumRR, midPower, sidePower float64
	for i, left := range s.Left {
		right := s.Right[i]
		mid := (left + right) / 2
		side := (left - right) / 2
		sumLR += left * right
		sumLL += left * left
		sumRR += right * right
		midPower += mid * mid
		sidePower += side * side
	}
	if sumLL <= 0 || sumRR <= 0 || midPower <= 0 {
		return Measurement{}, Measurement{}
	}
	correlation = Measured(sumLR/math.Sqrt(sumLL*sumRR), 1)
	widthDB = Measured(10*math.Log10(sidePower/midPower+1e-12), 1)
	return correlation, widthDB
}

// stereoBandWidths is the side-to-mid width of the low, mid and high bands.
// The band powers are absolute, not each spectrum's relative dB, because mid
// and side have different peaks and their ratios must be comparable.
func stereoBandWidths(ctx context.Context, s Signal, frameLen int) ([3]Measurement, error) {
	var bands [3]Measurement
	mid, side := midSideSignals(s)
	edges := [4]float64{20, stereoBandEdgesHz[0], stereoBandEdgesHz[1], 10000}

	midPowers, err := bandPowers(ctx, mid, frameLen, edges)
	if err != nil {
		return bands, err
	}
	sidePowers, err := bandPowers(ctx, side, frameLen, edges)
	if err != nil {
		return bands, err
	}
	for band := range bands {
		if midPowers[band] <= 0 {
			continue
		}
		bands[band] = Measured(10*math.Log10(sidePowers[band]/midPowers[band]+1e-12), 1)
	}
	return bands, nil
}

// midSideSignals splits the channels into mid and side signals.
func midSideSignals(s Signal) (mid, side Signal) {
	samples := len(s.Left)
	mid = Signal{SampleRate: s.SampleRate, Samples: make([]float64, samples)}
	side = Signal{SampleRate: s.SampleRate, Samples: make([]float64, samples)}
	for i, left := range s.Left {
		right := s.Right[i]
		mid.Samples[i] = (left + right) / 2
		side.Samples[i] = (left - right) / 2
	}
	return mid, side
}

// bandPowers sums the unnormalised power of each band, so two signals measured
// the same way can be compared directly.
func bandPowers(ctx context.Context, s Signal, frameLen int, edges [4]float64) ([3]float64, error) {
	var powers [3]float64
	frameLen = usableFrameLength(s, frameLen)
	if frameLen < 2 {
		return powers, nil
	}
	accumulated, _, err := accumulatePower(ctx, s, frameLen, hann(frameLen))
	if err != nil {
		return powers, err
	}

	binHz := float64(s.SampleRate) / float64(frameLen)
	for bin, power := range accumulated {
		freq := float64(bin) * binHz
		for band := 0; band < 3; band++ {
			if freq >= edges[band] && freq < edges[band+1] {
				powers[band] += power
			}
		}
	}
	return powers, nil
}

// minPartSplitCents is the pitch distance at which the two channels carry
// different lines rather than the same one. A quarter tone is wider than any
// stereo effect's detune and narrower than the smallest musical interval two
// players use.
const minPartSplitCents = 100

// EstimatePartSplit compares the pitch each channel carries. Two guitarists
// panned apart play different lines on one rig; a single performance through a
// stereo effect plays the same line on both. A mono signal, or a channel with
// no voiced pitch, reports unmeasured.
func EstimatePartSplit(ctx context.Context, s Signal, cfg PitchConfig) (Measurement, error) {
	if len(s.Left) == 0 || len(s.Left) != len(s.Right) {
		return Measurement{}, nil
	}
	left, err := TrackF0(ctx, channelSignal(s, s.Left), cfg)
	if err != nil {
		return Measurement{}, err
	}
	right, err := TrackF0(ctx, channelSignal(s, s.Right), cfg)
	if err != nil {
		return Measurement{}, err
	}
	if left.Voiced == 0 || right.Voiced == 0 || left.MedianHz <= 0 || right.MedianHz <= 0 {
		return Measurement{}, nil
	}
	cents := math.Abs(1200 * math.Log2(left.MedianHz/right.MedianHz))
	confidence := math.Min(float64(left.Voiced)/float64(maxInt(left.Frames, 1)),
		float64(right.Voiced)/float64(maxInt(right.Frames, 1)))
	return Measured(cents, clamp01(confidence)), nil
}

// channelSignal is one channel as a signal of its own, so a per-channel
// measurement cannot see the other one.
func channelSignal(s Signal, samples []float64) Signal {
	return Signal{SampleRate: s.SampleRate, Samples: samples}
}
