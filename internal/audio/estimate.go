package audio

import (
	"fmt"
	"math"
)

// DefaultMaxEstimatedSeconds is the analysis budget the CLI and MCP tool apply
// unless the caller raises it. Two minutes of audio is expected to analyse in
// well under a minute on current hardware.
const DefaultMaxEstimatedSeconds = 90

// estimateNanosPerOperation is a deliberately conservative cost for one YIN
// inner-loop iteration, inflated against the measured rate so the estimate
// errs on the side of refusing work rather than surprising the caller.
const estimateNanosPerOperation = 1.5

// Work is a pre-flight estimate of the analysis cost, derived from the signal
// length before any analysis runs. The estimate is linear in the sample count
// and independent of the signal's content.
type Work struct {
	DurationSeconds  float64 `json:"duration_seconds"`
	PitchFrames      int     `json:"pitch_frames"`
	SpectrumFrames   int     `json:"spectrum_frames"`
	EstimatedSeconds float64 `json:"estimated_seconds"`
}

// EstimateWork predicts how long Analyze will take. It exists so a caller can
// decide before committing: the dominant cost is the quadratic YIN difference
// function, while the remaining passes are linear. A mix skips the YIN pass.
func EstimateWork(s Signal, provenance Provenance, cfg Config) Work {
	cfg = cfg.withDefaults()
	work := Work{DurationSeconds: s.Duration().Seconds()}
	if s.SampleRate <= 0 || len(s.Samples) == 0 {
		return work
	}

	frameLen := int(cfg.Pitch.FrameSeconds * float64(s.SampleRate))
	hop := int(cfg.Pitch.HopSeconds * float64(s.SampleRate))
	if provenance.Input.Monophonic() && frameLen > 1 && hop > 0 && len(s.Samples) >= frameLen {
		work.PitchFrames = (len(s.Samples)-frameLen)/hop + 1
	}
	if cfg.SpectrumFrame > 1 && len(s.Samples) >= cfg.SpectrumFrame {
		work.SpectrumFrames = (len(s.Samples)-cfg.SpectrumFrame)/(cfg.SpectrumFrame/2) + 1
	}

	operations := pitchOperations(work, s, cfg)
	operations += float64(work.PitchFrames) * float64(frameLen) * 12             // per-frame validation FFT
	operations += float64(work.SpectrumFrames) * float64(cfg.SpectrumFrame) * 12 // FFT and accumulate
	operations += stereoOperations(work, s, cfg)
	operations += loudnessOperations(s)
	operations += rippleOperations(s)
	operations += float64(len(s.Samples)) * 8 // envelope, hum, delay, gap level

	work.EstimatedSeconds = operations*estimateNanosPerOperation/1e9 + 0.02
	return work
}

// rippleOperations is the cost of the frames the delay is read from when the
// envelope has no repeats: two long transforms each, capped at a fixed count, so
// a long file does not pay for it twice over.
func rippleOperations(s Signal) float64 {
	frameLen := rippleFrameLen(s)
	if frameLen <= 0 {
		return 0
	}
	frames := (len(s.Samples)-frameLen)/(frameLen/2) + 1
	frames = minInt(frames, rippleFrames)
	logarithm := math.Log2(float64(frameLen))
	return 2 * 5 * float64(frames) * float64(frameLen) * logarithm
}

// loudnessOperations is the cost of the K-weighting pre-filter and the gating
// blocks, which are linear passes over every channel. The true-peak
// interpolation runs only at local maxima, a fraction of that.
func loudnessOperations(s Signal) float64 {
	return float64(len(s.channels())) * float64(len(s.Samples)) * 16
}

// stereoOperations is the cost of the mid and side spectra plus the per-channel
// pitch comparison, paid only when the signal carries two channels.
func stereoOperations(work Work, s Signal, cfg Config) float64 {
	if len(s.Left) == 0 || len(s.Left) != len(s.Right) {
		return 0
	}
	operations := 2 * float64(work.SpectrumFrames) * float64(cfg.SpectrumFrame) * 12
	if work.PitchFrames > 0 {
		operations += 2 * pitchOperations(work, s, cfg)
	}
	return operations
}

// pitchOperations is one YIN pass: every frame against every lag.
func pitchOperations(work Work, s Signal, cfg Config) float64 {
	window := int(cfg.Pitch.FrameSeconds*float64(s.SampleRate)) / 2
	maxTau := minInt(window-1, int(float64(s.SampleRate)/cfg.Pitch.MinHz))
	return float64(work.PitchFrames) * float64(maxInt(window, 0)) * float64(maxInt(maxTau, 0))
}

// EstimateError reports a sample whose estimated runtime exceeds the caller's
// budget. It carries the estimate so the caller can report it instead of
// silently refusing.
type EstimateError struct {
	Work   Work
	Budget float64
}

// Error describes the refusal and how to proceed.
func (e *EstimateError) Error() string {
	return fmt.Sprintf(
		"audio: estimated analysis time %.1f s exceeds the %.0f s budget for %.1f s of audio; raise the budget to run it",
		e.Work.EstimatedSeconds, e.Budget, e.Work.DurationSeconds,
	)
}

// withDefaults fills any zero analysis window with its default.
func (c Config) withDefaults() Config {
	if c.Pitch.FrameSeconds <= 0 || c.Pitch.HopSeconds <= 0 {
		c.Pitch = DefaultPitchConfig
	}
	if c.SpectrumFrame <= 0 {
		c.SpectrumFrame = DefaultSpectrumFrame
	}
	return c
}
