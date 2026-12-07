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

// OpenAudio reads a WAV, RF64, FLAC or MP3 file and returns its mono mix.
func OpenAudio(path string) (Signal, error) {
	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".wav", ".rf64":
		return OpenWAV(path)
	case ".flac":
		return OpenFLAC(path)
	case ".mp3":
		return OpenMP3(path)
	default:
		return Signal{}, fmt.Errorf("audio: unsupported file %q (use WAV, RF64, FLAC or MP3)", path)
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

	var channels [][]float64
	for {
		decoded, err := stream.ParseNext()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Signal{}, fmt.Errorf("decode flac: %w", err)
		}
		channels = appendFLACFrame(channels, decoded, scale)
	}
	signal := Signal{SampleRate: int(info.SampleRate), Samples: mixChannels(channels)}
	if len(channels) >= 2 {
		signal.Left, signal.Right = channels[0], channels[1]
	}
	return signal, nil
}

// appendFLACFrame appends one frame's channel samples, scaled to full range.
func appendFLACFrame(channels [][]float64, decoded *frame.Frame, scale float64) [][]float64 {
	count := len(decoded.Subframes)
	if count == 0 {
		return channels
	}
	for len(channels) < count {
		channels = append(channels, nil)
	}
	samples := len(decoded.Subframes[0].Samples)
	for _, subframe := range decoded.Subframes[1:] {
		samples = minInt(samples, len(subframe.Samples))
	}
	for channel := 0; channel < count; channel++ {
		for i := 0; i < samples; i++ {
			channels[channel] = append(channels[channel], float64(decoded.Subframes[channel].Samples[i])*scale)
		}
	}
	return channels
}

// mixChannels averages the channels into a mono signal.
func mixChannels(channels [][]float64) []float64 {
	if len(channels) == 0 {
		return nil
	}
	count := len(channels[0])
	out := make([]float64, count)
	for i := 0; i < count; i++ {
		sum := 0.0
		for _, channel := range channels {
			sum += channel[i]
		}
		out[i] = sum / float64(len(channels))
	}
	return out
}
