package audio

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/mewkiz/flac"
	"github.com/mewkiz/flac/frame"
	"github.com/mewkiz/flac/meta"
)

func TestOpenFLACReadsTheSignal(t *testing.T) {
	path := writeTestFLAC(t, sine(220, 0.5, testRate), testRate)

	signal, err := OpenFLAC(path)
	if err != nil {
		t.Fatalf("open flac: %v", err)
	}
	if signal.SampleRate != testRate {
		t.Fatalf("sample rate = %d, want %d", signal.SampleRate, testRate)
	}
	if len(signal.Samples) != testRate/2 {
		t.Fatalf("samples = %d, want %d", len(signal.Samples), testRate/2)
	}
	if rms := signal.RMS(); math.Abs(rms-math.Sqrt2/2) > 0.02 {
		t.Fatalf("rms = %.3f, want about 0.707", rms)
	}
}

func TestOpenAudioDispatchesByExtension(t *testing.T) {
	wavPath := writeTestWAV(t, sine(220, 0.2, testRate))
	flacPath := writeTestFLAC(t, sine(220, 0.2, testRate), testRate)

	for _, path := range []string{wavPath, flacPath} {
		signal, err := OpenAudio(path)
		if err != nil {
			t.Fatalf("open %s: %v", filepath.Base(path), err)
		}
		if signal.SampleRate != testRate {
			t.Fatalf("%s sample rate = %d, want %d", filepath.Base(path), signal.SampleRate, testRate)
		}
	}

	if _, err := OpenAudio(filepath.Join(t.TempDir(), "sample.mp3")); err == nil {
		t.Fatal("an unsupported extension must be refused")
	}
}

func TestDecodeFLACRejectsGarbage(t *testing.T) {
	if _, err := DecodeFLAC(bytes.NewReader([]byte("not a flac stream"))); err == nil {
		t.Fatal("decoding garbage must fail")
	}
}

// writeTestFLAC encodes samples as a mono 16-bit FLAC in the test's temp dir.
func writeTestFLAC(t *testing.T, samples []float64, sampleRate int) string {
	t.Helper()
	info := &meta.StreamInfo{
		BlockSizeMin:  4096,
		BlockSizeMax:  4096,
		SampleRate:    uint32(sampleRate),
		NChannels:     1,
		BitsPerSample: 16,
		NSamples:      uint64(len(samples)),
	}

	var buffer bytes.Buffer
	encoder, err := flac.NewEncoder(&buffer, info)
	if err != nil {
		t.Fatalf("new flac encoder: %v", err)
	}
	for offset := 0; offset < len(samples); offset += 4096 {
		block := minInt(4096, len(samples)-offset)
		pcm := make([]int32, block)
		for i := range pcm {
			pcm[i] = int32(math.Round(math.Max(-1, math.Min(1, samples[offset+i])) * 32767))
		}
		encoded := &frame.Frame{
			Header: frame.Header{
				HasFixedBlockSize: true,
				BlockSize:         uint16(block),
				SampleRate:        uint32(sampleRate),
				Channels:          frame.ChannelsMono,
				BitsPerSample:     16,
			},
			Subframes: []*frame.Subframe{{
				SubHeader: frame.SubHeader{Pred: frame.PredVerbatim},
				Samples:   pcm,
				NSamples:  block,
			}},
		}
		if err := encoder.WriteFrame(encoded); err != nil {
			t.Fatalf("write flac frame: %v", err)
		}
	}
	if err := encoder.Close(); err != nil {
		t.Fatalf("close flac encoder: %v", err)
	}

	path := filepath.Join(t.TempDir(), "sample.flac")
	if err := os.WriteFile(path, buffer.Bytes(), 0o600); err != nil {
		t.Fatalf("write flac fixture: %v", err)
	}
	return path
}
