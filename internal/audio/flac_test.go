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

func TestOpenFLACKeepsStereoChannels(t *testing.T) {
	left := sine(220, 0.2, testRate)
	right := sine(330, 0.2, testRate)

	signal, err := OpenFLAC(writeFLAC(t, [][]float64{left, right}, testRate))
	if err != nil {
		t.Fatalf("open flac: %v", err)
	}
	if len(signal.Left) != len(left) || len(signal.Right) != len(right) {
		t.Fatalf("channels %d/%d, want %d/%d", len(signal.Left), len(signal.Right), len(left), len(right))
	}
	if math.Abs(signal.Left[1000]-left[1000]) > 0.01 || math.Abs(signal.Right[1000]-right[1000]) > 0.01 {
		t.Fatalf("channels = %.3f/%.3f, want %.3f/%.3f", signal.Left[1000], signal.Right[1000], left[1000], right[1000])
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
	return writeFLAC(t, [][]float64{samples}, sampleRate)
}

// pcm16 quantises one channel block to signed 16-bit.
func pcm16(samples []float64, offset, count int) []int32 {
	out := make([]int32, count)
	for i := range out {
		out[i] = int32(math.Round(math.Max(-1, math.Min(1, samples[offset+i])) * 32767))
	}
	return out
}

// writeFLAC encodes equal-length channels as a 16-bit FLAC.
func writeFLAC(t *testing.T, channels [][]float64, sampleRate int) string {
	t.Helper()
	if len(channels) == 0 || len(channels[0]) == 0 {
		t.Fatal("writeFLAC needs at least one non-empty channel")
	}
	count := len(channels)
	mode := frame.ChannelsMono
	if count == 2 {
		mode = frame.ChannelsLR
	}
	info := &meta.StreamInfo{
		BlockSizeMin:  4096,
		BlockSizeMax:  4096,
		SampleRate:    uint32(sampleRate),
		NChannels:     uint8(count),
		BitsPerSample: 16,
		NSamples:      uint64(len(channels[0])),
	}

	var buffer bytes.Buffer
	encoder, err := flac.NewEncoder(&buffer, info)
	if err != nil {
		t.Fatalf("new flac encoder: %v", err)
	}
	total := len(channels[0])
	for offset := 0; offset < total; offset += 4096 {
		block := minInt(4096, total-offset)
		encoded := &frame.Frame{Header: frame.Header{
			HasFixedBlockSize: true,
			BlockSize:         uint16(block),
			SampleRate:        uint32(sampleRate),
			Channels:          mode,
			BitsPerSample:     16,
		}}
		for _, channel := range channels {
			encoded.Subframes = append(encoded.Subframes, &frame.Subframe{
				SubHeader: frame.SubHeader{Pred: frame.PredVerbatim},
				Samples:   pcm16(channel, offset, block),
				NSamples:  block,
			})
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
