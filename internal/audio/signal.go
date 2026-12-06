package audio

import (
	"math"
	"time"
)

// Signal is a mono analysis signal. Analysis is mono because every descriptor
// in a Profile describes one source; stereo width is measured separately, from
// the channels before they are mixed.
type Signal struct {
	SampleRate int
	Samples    []float64
}

// Duration is the length of the signal.
func (s Signal) Duration() time.Duration {
	if s.SampleRate <= 0 {
		return 0
	}
	return time.Duration(float64(len(s.Samples)) / float64(s.SampleRate) * float64(time.Second))
}

// RMS is the root mean square of the signal.
func (s Signal) RMS() float64 {
	if len(s.Samples) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range s.Samples {
		sum += v * v
	}
	return math.Sqrt(sum / float64(len(s.Samples)))
}

// Peak is the largest absolute sample.
func (s Signal) Peak() float64 {
	peak := 0.0
	for _, v := range s.Samples {
		if abs := math.Abs(v); abs > peak {
			peak = abs
		}
	}
	return peak
}
