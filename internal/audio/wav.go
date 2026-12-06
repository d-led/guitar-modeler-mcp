package audio

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"

	wav "github.com/tphakala/go-wav"
	"github.com/tphakala/go-wav/pcm"
)

// OpenWAV reads a WAV or RF64 file and returns its mono mix.
func OpenWAV(path string) (Signal, error) {
	f, err := os.Open(path) // #nosec G304 -- the caller names the sample to analyse
	if err != nil {
		return Signal{}, err
	}
	defer func() { _ = f.Close() }()
	return DecodeWAV(f)
}

// DecodeWAV decodes a WAV or RF64 stream into a mono signal. Channels are
// averaged rather than summed, so the result keeps the input's peak scale.
func DecodeWAV(r io.Reader) (Signal, error) {
	data, info, err := pcm.DecodeInterleaved(r)
	if err != nil {
		return Signal{}, fmt.Errorf("decode wav: %w", err)
	}
	if info.SampleRate <= 0 || info.Channels <= 0 {
		return Signal{}, fmt.Errorf("decode wav: invalid stream %d Hz, %d channels", info.SampleRate, info.Channels)
	}
	values, err := decodeFloats(data, info)
	if err != nil {
		return Signal{}, err
	}
	signal := Signal{SampleRate: info.SampleRate, Samples: mixToMono(values, info.Channels)}
	if info.Channels >= 2 {
		signal.Left = channelValues(values, info.Channels, 0)
		signal.Right = channelValues(values, info.Channels, 1)
	}
	return signal, nil
}

// decodeFloats converts interleaved little-endian samples to full-scale
// floats in [-1, 1].
func decodeFloats(data []byte, info wav.StreamInfo) ([]float64, error) {
	width := info.BitDepth / 8
	if width <= 0 {
		return nil, fmt.Errorf("decode wav: invalid bit depth %d", info.BitDepth)
	}
	if len(data)%width != 0 {
		return nil, fmt.Errorf("decode wav: %d bytes is not a whole number of %d-bit samples", len(data), info.BitDepth)
	}
	out := make([]float64, len(data)/width)
	for i := range out {
		out[i] = decodeSample(data[i*width:(i+1)*width], info)
	}
	return out, nil
}

// decodeSample converts one sample. The format switch is exhaustive for the
// widths the decoder can report; an unexpected combination is a programming
// error and yields NaN, which the caller reports as an invalid stream.
func decodeSample(b []byte, info wav.StreamInfo) float64 {
	if info.Format == wav.SampleFormatFloat {
		switch len(b) {
		case 4:
			return float64(math.Float32frombits(binary.LittleEndian.Uint32(b)))
		case 8:
			return math.Float64frombits(binary.LittleEndian.Uint64(b))
		}
		return math.NaN()
	}
	switch len(b) {
	case 1:
		return (float64(b[0]) - 128) / 128
	case 2:
		return float64(int16(binary.LittleEndian.Uint16(b))) / 32768 // #nosec G115 -- a PCM sample is two's complement, so the wrap is the decode
	case 3:
		return float64(int24(b)) / 8388608
	case 4:
		return float64(int32(binary.LittleEndian.Uint32(b))) / 2147483648 // #nosec G115 -- a PCM sample is two's complement, so the wrap is the decode
	}
	return math.NaN()
}

// int24 sign-extends a 3-byte little-endian two's complement sample.
func int24(b []byte) int32 {
	v := int32(b[0]) | int32(b[1])<<8 | int32(b[2])<<16
	if v&0x800000 != 0 {
		v |= ^int32(0xFFFFFF)
	}
	return v
}

// mixToMono averages interleaved channels. A trailing partial frame is
// dropped.
func mixToMono(values []float64, channels int) []float64 {
	frames := len(values) / channels
	out := make([]float64, frames)
	for frame := 0; frame < frames; frame++ {
		sum := 0.0
		for channel := 0; channel < channels; channel++ {
			sum += values[frame*channels+channel]
		}
		out[frame] = sum / float64(channels)
	}
	return out
}

// channelValues deinterleaves one channel.
func channelValues(values []float64, channels, index int) []float64 {
	frames := len(values) / channels
	out := make([]float64, frames)
	for frame := 0; frame < frames; frame++ {
		out[frame] = values[frame*channels+index]
	}
	return out
}
