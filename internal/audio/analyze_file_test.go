package audio

import (
	"bytes"
	"context"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/tphakala/go-wav/pcm"
)

func TestAnalyzeFileRecordsProvenance(t *testing.T) {
	path := writeTestWAV(t, harmonicTone(110, 1, testRate, func(h int) float64 { return 1 / float64(h) }))

	profile, err := AnalyzeFile(context.Background(), path, Provenance{Input: "di", PickupPosition: "bridge"}, FileOptions{MaxEstimatedSeconds: DefaultMaxEstimatedSeconds})
	if err != nil {
		t.Fatalf("analyze file: %v", err)
	}
	if profile.Provenance.Input != "di" || profile.Provenance.PickupPosition != "bridge" {
		t.Fatalf("provenance = %+v, want the supplied metadata", profile.Provenance)
	}
	if contains(profile.Uncertain, "provenance.input") {
		t.Fatalf("uncertain = %v, must not ask for a supplied input type", profile.Uncertain)
	}
	if profile.Instrument.F0MedianHz.Value < 100 || profile.Instrument.F0MedianHz.Value > 120 {
		t.Fatalf("f0 = %.1f Hz, want about 110 Hz", profile.Instrument.F0MedianHz.Value)
	}
}

func TestAnalyzeFileRejectsAMissingFile(t *testing.T) {
	if _, err := AnalyzeFile(context.Background(), filepath.Join(t.TempDir(), "missing.wav"), Provenance{}, FileOptions{MaxEstimatedSeconds: DefaultMaxEstimatedSeconds}); err == nil {
		t.Fatal("a missing file must fail")
	}
}

// writeTestWAV encodes samples as a 16-bit mono WAV in the test's temp dir.
func writeTestWAV(t *testing.T, samples []float64) string {
	t.Helper()
	raw := make([]byte, len(samples)*2)
	for i, sample := range samples {
		scaled := int16(math.Round(math.Max(-1, math.Min(1, sample)) * 32767))
		binary.LittleEndian.PutUint16(raw[i*2:], uint16(scaled))
	}

	var buffer bytes.Buffer
	config := pcm.Config{SampleRate: testRate, Channels: 1, BitDepth: 16}
	if err := pcm.EncodeInterleaved(&buffer, config, raw); err != nil {
		t.Fatalf("encode fixture: %v", err)
	}

	path := filepath.Join(t.TempDir(), "sample.wav")
	if err := os.WriteFile(path, buffer.Bytes(), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return path
}
