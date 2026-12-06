package audio

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/mewkiz/flac"
	"github.com/mewkiz/flac/frame"
)

// OpenAudio reads a WAV, RF64 or FLAC file and returns its mono mix.
func OpenAudio(path string) (Signal, error) {
	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".wav", ".rf64":
		return OpenWAV(path)
	case ".flac":
		return OpenFLAC(path)
	default:
		return Signal{}, fmt.Errorf("audio: unsupported file %q (use WAV, RF64 or FLAC)", path)
	}
}

// OpenFLAC reads a FLAC file and returns its mono mix.
func OpenFLAC(path string) (Signal, error) {
	f, err := os.Open(path) // #nosec G304 -- the caller names the sample to analyse
	if err != nil {
		return Signal{}, err
	}
	defer func() { _ = f.Close() }()
	return DecodeFLAC(f)
}

// DecodeFLAC decodes a FLAC stream into a mono signal. Channels are averaged
// rather than summed, so the result keeps the input's full-scale range.
func DecodeFLAC(r io.Reader) (Signal, error) {
	stream, err := flac.Parse(r)
	if err != nil {
		return Signal{}, fmt.Errorf("decode flac: %w", err)
	}
	defer func() { _ = stream.Close() }()

	info := stream.Info
	if info.SampleRate == 0 || info.NChannels == 0 || info.BitsPerSample == 0 {
		return Signal{}, errors.New("decode flac: invalid stream info")
	}
	scale := 1 / float64(int64(1)<<(info.BitsPerSample-1))

	var mono []float64
	for {
		decoded, err := stream.ParseNext()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Signal{}, fmt.Errorf("decode flac: %w", err)
		}
		mono = append(mono, mixFLACFrame(decoded, scale)...)
	}
	return Signal{SampleRate: int(info.SampleRate), Samples: mono}, nil
}

// mixFLACFrame averages one frame's channels into full-scale floats.
func mixFLACFrame(decoded *frame.Frame, scale float64) []float64 {
	channels := len(decoded.Subframes)
	if channels == 0 {
		return nil
	}
	count := len(decoded.Subframes[0].Samples)
	for _, subframe := range decoded.Subframes[1:] {
		count = minInt(count, len(subframe.Samples))
	}

	out := make([]float64, count)
	for i := 0; i < count; i++ {
		sum := 0.0
		for channel := 0; channel < channels; channel++ {
			sum += float64(decoded.Subframes[channel].Samples[i]) * scale
		}
		out[i] = sum / float64(channels)
	}
	return out
}
