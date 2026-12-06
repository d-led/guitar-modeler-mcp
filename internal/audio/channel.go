package audio

import "fmt"

// ChannelKind names which channel of a stereo file a mono analysis reads.
type ChannelKind string

const (
	// ChannelMix is the downmix of both channels, which is what a mono source
	// and a plain "listen to the file" both mean.
	ChannelMix ChannelKind = "mix"
	// ChannelLeft and ChannelRight read one side as it is.
	ChannelLeft  ChannelKind = "left"
	ChannelRight ChannelKind = "right"
	// ChannelSide is the difference L-R: what is panned wide survives, what is
	// centred cancels. A mix with the guitars panned and the bass, kick and
	// lead vocal in the middle yields a guitar bus without a stem separator.
	// It is cheap and it is not separation: a centred guitar cancels with
	// everything else that is centred.
	ChannelSide ChannelKind = "side"
)

// ChannelKinds lists the accepted names for help text and errors.
func ChannelKinds() []string {
	return []string{string(ChannelMix), string(ChannelLeft), string(ChannelRight), string(ChannelSide)}
}

// ParseChannelKind reads a channel name; empty means the downmix.
func ParseChannelKind(name string) (ChannelKind, error) {
	switch kind := ChannelKind(name); kind {
	case "":
		return ChannelMix, nil
	case ChannelMix, ChannelLeft, ChannelRight, ChannelSide:
		return kind, nil
	default:
		return "", fmt.Errorf("audio: unknown channel %q (want %s, %s, %s or %s)",
			name, ChannelMix, ChannelLeft, ChannelRight, ChannelSide)
	}
}

// Channel returns the mono signal a mono analysis should read: the downmix, one
// side, or their difference. The result carries no Left/Right pair, because one
// extracted channel has no stereo image left to measure.
//
// The difference is taken unhalved, so the side channel of a signal split
// equally between the two sides reads 6 dB hot; that moves an absolute level,
// never a shape.
func (s Signal) Channel(kind ChannelKind) (Signal, error) {
	switch kind {
	case "", ChannelMix:
		return s, nil
	case ChannelLeft, ChannelRight, ChannelSide:
	default:
		return Signal{}, fmt.Errorf("audio: unknown channel %q (want %s, %s, %s or %s)",
			kind, ChannelMix, ChannelLeft, ChannelRight, ChannelSide)
	}
	if len(s.Left) == 0 || len(s.Left) != len(s.Right) {
		return Signal{}, fmt.Errorf("audio: a mono signal has no %s channel to read; it needs two", kind)
	}
	samples := make([]float64, len(s.Left))
	for i := range samples {
		samples[i] = channelSample(s, kind, i)
	}
	return Signal{SampleRate: s.SampleRate, Samples: samples}, nil
}

// channelSample is one sample of the requested channel.
func channelSample(s Signal, kind ChannelKind, i int) float64 {
	switch kind {
	case ChannelLeft:
		return s.Left[i]
	case ChannelRight:
		return s.Right[i]
	default:
		return s.Left[i] - s.Right[i]
	}
}
