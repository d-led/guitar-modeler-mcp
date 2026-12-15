package audio

import (
	"context"
	"math"
	"sort"
)

// PitchConfig controls frame-based fundamental-frequency tracking.
type PitchConfig struct {
	FrameSeconds float64
	HopSeconds   float64
	MinHz        float64
	MaxHz        float64
}

// DefaultPitchConfig is tuned for guitar and bass: a 100 ms frame spans three
// periods of a 30 Hz bass note, and a 25 ms hop resolves note changes.
var DefaultPitchConfig = PitchConfig{
	FrameSeconds: 0.1,
	HopSeconds:   0.025,
	MinHz:        30,
	MaxHz:        1500,
}

// PitchEstimate is one frame's fundamental and its periodicity in [0, 1].
type PitchEstimate struct {
	Hz      float64
	Clarity float64
}

// yinThreshold accepts the first dip of the normalised difference function
// below this value; 0.15 is the value from the original YIN paper.
const yinThreshold = 0.15

// framePitch is one voiced frame, kept so harmonic analysis can reuse the
// signal window it was measured on.
type framePitch struct {
	Start int
	PitchEstimate
}

// F0Track is the pitch statistics of a monophonic sample.
type F0Track struct {
	MedianHz float64
	MinHz    float64
	MaxHz    float64
	Voiced   int
	Frames   int

	FrameLen int
	frames   []framePitch
}

// frameGateShare is how far below the loudest voiced frame a frame may sit and
// still be read for pitch. A recorder's floor is smooth enough for YIN to find
// a periodicity in it, so without the gate the floor is voiced: a THR-II take
// of a 1.5 s note inside 6 s read 50 Hz on 87% of its frames and the
// instrument class followed the floor into "bass".
const frameGateShare = 0.01

// TrackF0 estimates the fundamental frame by frame and summarises the voiced
// frames. Cancellation is checked between frames.
func TrackF0(ctx context.Context, s Signal, cfg PitchConfig) (F0Track, error) {
	frameLen := int(cfg.FrameSeconds * float64(s.SampleRate))
	hop := int(cfg.HopSeconds * float64(s.SampleRate))
	if frameLen <= 0 || hop <= 0 {
		return F0Track{}, nil
	}

	var track F0Track
	track.FrameLen = frameLen
	candidates, frames, err := pitchedFrames(ctx, s, cfg, frameLen, hop)
	if err != nil {
		return F0Track{}, err
	}
	track.Frames = frames
	gate := loudest(candidates) * frameGateShare
	for _, c := range candidates {
		if c.level >= gate {
			track.frames = append(track.frames, c.frame)
		}
	}
	track.Voiced = len(track.frames)
	track.summarise()
	return track, nil
}

// pitchedCandidate is one frame EstimateF0 found a pitch in, with the level
// the gate weighs it by.
type pitchedCandidate struct {
	frame framePitch
	level float64
}

// pitchedFrames runs EstimateF0 over the take's frames. The candidate's level
// is the level of the half of the frame the difference function actually
// reads: a note that starts in the frame's second half puts a loud level into
// the whole frame while the pitch reported is the quiet floor's.
func pitchedFrames(ctx context.Context, s Signal, cfg PitchConfig, frameLen, hop int) ([]pitchedCandidate, int, error) {
	window, _, _, ok := yinBounds(frameLen, s.SampleRate, cfg.MinHz, cfg.MaxHz)
	if !ok {
		return nil, 0, nil
	}
	var candidates []pitchedCandidate
	frames := 0
	for start := 0; start+frameLen <= len(s.Samples); start += hop {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		frames++
		frame := s.Samples[start : start+frameLen]
		estimate, voiced := EstimateF0(frame, s.SampleRate, cfg.MinHz, cfg.MaxHz)
		if !voiced {
			continue
		}
		candidates = append(candidates, pitchedCandidate{
			frame: framePitch{Start: start, PitchEstimate: estimate},
			level: rms(meanCentred(frame[:window])),
		})
	}
	return candidates, frames, nil
}

// loudest is the level of the loudest candidate, which the gate is a share of.
func loudest(candidates []pitchedCandidate) float64 {
	level := 0.0
	for _, c := range candidates {
		level = math.Max(level, c.level)
	}
	return level
}

// summarise fills the median and range from the voiced frames.
func (t *F0Track) summarise() {
	t.MedianHz, t.MinHz, t.MaxHz = 0, 0, 0
	if len(t.frames) == 0 {
		return
	}
	values := make([]float64, len(t.frames))
	t.MinHz, t.MaxHz = math.Inf(1), math.Inf(-1)
	for i, frame := range t.frames {
		values[i] = frame.Hz
		t.MinHz = math.Min(t.MinHz, frame.Hz)
		t.MaxHz = math.Max(t.MaxHz, frame.Hz)
	}
	t.MedianHz = median(values)
}

// EstimateF0 estimates the fundamental of one frame with YIN: the cumulative
// mean normalised difference function, its first dip below the absolute
// threshold, and parabolic interpolation around it. ok is false for a frame
// that is too quiet or not periodic enough to call a pitch.
func EstimateF0(frame []float64, sampleRate int, minHz, maxHz float64) (PitchEstimate, bool) {
	window, minTau, maxTau, ok := yinBounds(len(frame), sampleRate, minHz, maxHz)
	if !ok {
		return PitchEstimate{}, false
	}
	if rms(meanCentred(frame)) < 1e-4 {
		return PitchEstimate{}, false
	}

	difference := yinDifference(frame, window, maxTau)
	normalised := cumulativeMeanNormalised(difference)

	tau := firstDip(normalised, minTau, maxTau)
	if tau < 0 {
		return PitchEstimate{}, false
	}
	refined := parabolicTau(normalised, tau)
	clarity := 1 - interpolate(normalised, refined)
	if clarity <= 0 {
		return PitchEstimate{}, false
	}
	return PitchEstimate{Hz: float64(sampleRate) / refined, Clarity: clarity}, true
}

// yinBounds validates the search range and clamps it to the frame.
func yinBounds(frameLen, sampleRate int, minHz, maxHz float64) (window, minTau, maxTau int, ok bool) {
	if sampleRate <= 0 || minHz <= 0 || maxHz <= minHz {
		return 0, 0, 0, false
	}
	window = frameLen / 2
	maxTau = int(float64(sampleRate) / minHz)
	if maxTau >= window {
		maxTau = window - 1
	}
	minTau = int(float64(sampleRate) / maxHz)
	if minTau < 2 {
		minTau = 2
	}
	if window <= 0 || maxTau <= minTau {
		return 0, 0, 0, false
	}
	return window, minTau, maxTau, true
}

// yinDifference is d(tau) = sum (x[j] - x[j+tau])^2 for tau in [1, maxTau].
func yinDifference(frame []float64, window, maxTau int) []float64 {
	d := make([]float64, maxTau+1)
	for tau := 1; tau <= maxTau; tau++ {
		sum := 0.0
		for j := 0; j < window; j++ {
			delta := frame[j] - frame[j+tau]
			sum += delta * delta
		}
		d[tau] = sum
	}
	return d
}

// cumulativeMeanNormalised is d'(tau) with d'(0) = 1.
func cumulativeMeanNormalised(d []float64) []float64 {
	out := make([]float64, len(d))
	out[0] = 1
	running := 0.0
	for tau := 1; tau < len(d); tau++ {
		running += d[tau]
		if running == 0 {
			out[tau] = 1
			continue
		}
		out[tau] = d[tau] * float64(tau) / running
	}
	return out
}

// firstDip returns the first local minimum below the absolute threshold, or
// the global minimum when no dip qualifies, or -1 when nothing is periodic.
func firstDip(normalised []float64, minTau, maxTau int) int {
	for tau := minTau; tau < maxTau; tau++ {
		if normalised[tau] < yinThreshold && normalised[tau] <= normalised[tau+1] {
			return tau
		}
	}
	best, bestValue := -1, math.Inf(1)
	for tau := minTau; tau <= maxTau; tau++ {
		if normalised[tau] < bestValue {
			best, bestValue = tau, normalised[tau]
		}
	}
	if bestValue >= 0.4 {
		return -1
	}
	return best
}

// parabolicTau refines an integer lag to sub-sample precision.
func parabolicTau(normalised []float64, tau int) float64 {
	if tau <= 1 || tau+1 >= len(normalised) {
		return float64(tau)
	}
	left, centre, right := normalised[tau-1], normalised[tau], normalised[tau+1]
	denominator := left - 2*centre + right
	if denominator == 0 {
		return float64(tau)
	}
	return float64(tau) + 0.5*(left-right)/denominator
}

// interpolate samples the normalised curve at a fractional lag.
func interpolate(values []float64, tau float64) float64 {
	index := int(math.Floor(tau))
	if index < 0 {
		return values[0]
	}
	if index+1 >= len(values) {
		return values[len(values)-1]
	}
	fraction := tau - float64(index)
	return values[index]*(1-fraction) + values[index+1]*fraction
}

// meanCentred returns the frame with its mean removed, which keeps DC out of
// the difference function.
func meanCentred(frame []float64) []float64 {
	if len(frame) == 0 {
		return nil
	}
	mean := 0.0
	for _, v := range frame {
		mean += v
	}
	mean /= float64(len(frame))
	out := make([]float64, len(frame))
	for i, v := range frame {
		out[i] = v - mean
	}
	return out
}

// median returns the middle value, averaging the two central values for an
// even count. It sorts its input.
func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sort.Float64s(values)
	middle := len(values) / 2
	if len(values)%2 == 1 {
		return values[middle]
	}
	return (values[middle-1] + values[middle]) / 2
}

// rms is the root mean square of a slice.
func rms(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v * v
	}
	return math.Sqrt(sum / float64(len(values)))
}
