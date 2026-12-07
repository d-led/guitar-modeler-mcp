package audio

import (
	"encoding/binary"
	"fmt"
	"io"

	"os"

	"github.com/hajimehoshi/go-mp3"
)

// OpenMP3 reads an MP3 file and returns its mono mix.
func OpenMP3(path string) (Signal, error) {
	f, err := os.Open(path) // #nosec G304 -- the caller names the sample to analyse
	if err != nil {
		return Signal{}, err
	}
	defer func() { _ = f.Close() }()
	return DecodeMP3(f)
}

// DecodeMP3 decodes an MP3 stream into a mono signal, so a take straight from a
// phone or a video can be analysed without a converter. The channels are averaged
// rather than summed, which keeps the input's full-scale range.
func DecodeMP3(r io.Reader) (Signal, error) {
	decoder, err := mp3.NewDecoder(r)
	if err != nil {
		return Signal{}, fmt.Errorf("decode mp3: %w", err)
	}
	pcm, err := io.ReadAll(decoder)
	if err != nil {
		return Signal{}, fmt.Errorf("decode mp3: %w", err)
	}
	samples, err := stereoPCMToMono(pcm)
	if err != nil {
		return Signal{}, err
	}
	if len(samples) == 0 {
		return Signal{}, fmt.Errorf("decode mp3: the stream holds no audio")
	}
	return Signal{SampleRate: decoder.SampleRate(), Samples: samples}, nil
}

// stereoPCMToMono averages the two channels of signed 16-bit little-endian
// interleaved samples.
func stereoPCMToMono(pcm []byte) ([]float64, error) {
	if len(pcm)%(2*bytesPerSample) != 0 {
		return nil, fmt.Errorf("decode mp3: %d bytes is not a whole number of stereo samples", len(pcm))
	}
	frames := len(pcm) / (2 * bytesPerSample)
	samples := make([]float64, frames)
	for i := range samples {
		samples[i] = (sampleValue(pcm[i*4:]) + sampleValue(pcm[i*4+2:])) / 2
	}
	return samples, nil
}

// sampleValue reads one signed 16-bit little-endian value as a fraction of full
// scale. The two halves of a negative number's range are read separately rather
// than the bits being reinterpreted, which keeps the conversion honest for a
// static checker and the arithmetic exact.
func sampleValue(raw []byte) float64 {
	const fullScale = 32768
	value := binary.LittleEndian.Uint16(raw)
	if value >= fullScale {
		return (float64(value) - 2*fullScale) / fullScale
	}
	return float64(value) / fullScale
}

// bytesPerSample is the width of one 16-bit channel value.
const bytesPerSample = 2
