package audio

import (
	"errors"
	"fmt"
	"time"
)

// FileOptions say what of a file the analysis reads. The zero value analyses
// the whole file, downmixed.
type FileOptions struct {
	// Channel selects the downmix (default), one side, or their difference.
	Channel ChannelKind
	// Start skips the first part of the file; zero starts at the beginning.
	Start time.Duration
	// Length limits how much is read after Start; zero reads to the end.
	Length time.Duration
	// MaxEstimatedSeconds refuses the file when the estimate exceeds it; zero
	// disables the budget.
	MaxEstimatedSeconds float64
}

// Seconds converts a duration written as seconds, which is what a CLI flag and
// a JSON number both carry, into the Duration the options take.
func Seconds(value float64) time.Duration {
	return time.Duration(value * float64(time.Second))
}

// Window returns the part of the signal between start and start+length; a zero
// length runs to the end. A stereo pair is trimmed with the mix, so a channel
// can be selected after it.
func (s Signal) Window(start, length time.Duration) (Signal, error) {
	if start < 0 || length < 0 {
		return Signal{}, errors.New("audio: a window cannot start or run backwards")
	}
	if s.SampleRate <= 0 {
		return Signal{}, errors.New("audio: signal has no sample rate")
	}
	first := int(start.Seconds() * float64(s.SampleRate))
	if first >= len(s.Samples) {
		return Signal{}, fmt.Errorf("audio: the window starts at %.2f s, past the %.2f s of audio",
			start.Seconds(), s.Duration().Seconds())
	}
	last := len(s.Samples)
	if length > 0 {
		last = minInt(len(s.Samples), first+int(length.Seconds()*float64(s.SampleRate)))
	}

	trimmed := s
	trimmed.Samples = s.Samples[first:last]
	if len(s.Left) == len(s.Right) && len(s.Left) == len(s.Samples) {
		trimmed.Left, trimmed.Right = s.Left[first:last], s.Right[first:last]
	} else {
		trimmed.Left, trimmed.Right = nil, nil
	}
	return trimmed, nil
}
