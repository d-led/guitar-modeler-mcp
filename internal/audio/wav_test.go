package audio

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"

	"github.com/tphakala/go-wav/pcm"
)

func TestDecodeWAVMixesChannelsToMono(t *testing.T) {
	signal := decodeStereoWAVFixture(t)
	if signal.SampleRate != 8000 {
		t.Fatalf("sample rate = %d, want 8000", signal.SampleRate)
	}
	assertSamples(t, signal.Samples, []float64{2000.0 / 32768, -2000.0 / 32768})
	assertFirstFrame(t, signal, 1000.0/32768, 3000.0/32768)
}

// decodeStereoWAVFixture encodes two stereo frames and decodes them.
func decodeStereoWAVFixture(t *testing.T) Signal {
	t.Helper()
	var buf bytes.Buffer
	cfg := pcm.Config{SampleRate: 8000, Channels: 2, BitDepth: 16}
	// Frames: (1000, 3000), (-1000, -3000).
	if err := pcm.EncodeInterleaved(&buf, cfg, le16(1000, 3000, -1000, -3000)); err != nil {
		t.Fatalf("encode fixture: %v", err)
	}
	signal, err := DecodeWAV(&buf)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	return signal
}

// assertSamples compares a mono signal with expected values.
func assertSamples(t *testing.T, got, want []float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("sample count = %d, want %d", len(got), len(want))
	}
	for i, value := range got {
		if math.Abs(value-want[i]) > 1e-9 {
			t.Fatalf("sample %d = %v, want %v", i, value, want[i])
		}
	}
}

// assertFirstFrame checks that the stereo channels were kept.
func assertFirstFrame(t *testing.T, signal Signal, left, right float64) {
	t.Helper()
	if len(signal.Left) != len(signal.Samples) || len(signal.Right) != len(signal.Samples) {
		t.Fatalf("stereo channels %d/%d, want %d each", len(signal.Left), len(signal.Right), len(signal.Samples))
	}
	if math.Abs(signal.Left[0]-left) > 1e-9 || math.Abs(signal.Right[0]-right) > 1e-9 {
		t.Fatalf("first frame = %v/%v, want %v/%v", signal.Left[0], signal.Right[0], left, right)
	}
}

func TestDecodeWAVRejectsNonAudio(t *testing.T) {
	if _, err := DecodeWAV(bytes.NewReader([]byte("not a wave file"))); err == nil {
		t.Fatal("decoding garbage must fail")
	}
}

func TestSignalDurationAndPeak(t *testing.T) {
	signal := Signal{SampleRate: 1000, Samples: []float64{0.5, -0.7, 0.1}}
	if got, want := signal.Duration().Milliseconds(), int64(3); got != want {
		t.Fatalf("duration = %d ms, want %d", got, want)
	}
	if got, want := signal.Peak(), 0.7; math.Abs(got-want) > 1e-12 {
		t.Fatalf("peak = %v, want %v", got, want)
	}
}

// le16 packs signed 16-bit samples as little-endian bytes.
func le16(samples ...int16) []byte {
	b := make([]byte, len(samples)*2)
	for i, s := range samples {
		binary.LittleEndian.PutUint16(b[i*2:], uint16(s))
	}
	return b
}
