package tools

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tphakala/go-wav/pcm"
)

// sketch_preset is the tool an agent uses when there is no preset to start
// from, so what it answers has to carry both files, the draft itself and the
// assumptions the draft rests on.
func TestIntegrationSketchPresetWritesADraftAndADeviceFile(t *testing.T) {
	server := newIntegrationServer(t)
	dir := t.TempDir()

	out := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name": "sketch_preset",
		"arguments": map[string]any{
			"file": writeSketchFixture(t, dir), "target_device": "gigboard", "name": "Tool Draft",
		},
	}))

	mustContain(t, out, `"intermediate"`, `"device_file"`, `"notes"`, `"preset"`, `"version"`, `"hint"`)
	if !strings.Contains(out, filepath.Join(dir, "Tool Draft.ir.json")) {
		t.Fatalf("the draft is not in the directory that was asked for:\n%s", out)
	}
}

func TestIntegrationSketchPresetStopsAtTheDraftForCortexCloud(t *testing.T) {
	server := newIntegrationServer(t)
	dir := t.TempDir()

	out := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name": "sketch_preset",
		"arguments": map[string]any{
			"file": writeSketchFixture(t, dir), "target_device": "quad-cortex",
		},
	}))

	if strings.Contains(out, `"device_file"`) {
		t.Fatalf("a Quad Cortex draft claims a device file, and the unit takes none:\n%s", out)
	}
	mustContain(t, out, "Cortex Cloud")
}

// writeSketchFixture writes a 3 s harmonic tone: enough for a gain class and a
// tone, and nothing else.
func writeSketchFixture(t *testing.T, dir string) string {
	t.Helper()
	return writeSketchTone(t, dir, 110, "take.wav")
}

// writeSketchTone writes a steady harmonic series at the given fundamental, its
// harmonics falling as 1/h: the shape the gain class reads a slope and a crest
// factor off.
func writeSketchTone(t *testing.T, dir string, hz float64, name string) string {
	t.Helper()
	const (
		sampleRate = 44100
		seconds    = 3
	)
	samples := make([]int16, sampleRate*seconds)
	for i := range samples {
		position := float64(i) / sampleRate
		value := 0.0
		for harmonic := 1; harmonic <= 8; harmonic++ {
			value += math.Sin(2*math.Pi*hz*float64(harmonic)*position) / float64(harmonic)
		}
		samples[i] = int16(math.Round(0.15 * value * 32767))
	}
	raw := make([]byte, len(samples)*2)
	for i, sample := range samples {
		binary.LittleEndian.PutUint16(raw[i*2:], uint16(sample))
	}

	var buffer bytes.Buffer
	if err := pcm.EncodeInterleaved(&buffer, pcm.Config{SampleRate: sampleRate, Channels: 1, BitDepth: 16}, raw); err != nil {
		t.Fatalf("encode the fixture: %v", err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, buffer.Bytes(), 0o600); err != nil {
		t.Fatalf("write the fixture: %v", err)
	}
	return path
}

// TestIntegrationSketchPresetClassesAnAmpTakeByItsCrest: this steady tone has a
// -32 dB/oct harmonic slope, which reads clean as a DI take, and a 5.6 dB crest
// factor, which reads high gain as an amp take - and the draft follows.
func TestIntegrationSketchPresetClassesAnAmpTakeByItsCrest(t *testing.T) {
	server := newIntegrationServer(t)
	dir := t.TempDir()
	file := writeSketchTone(t, dir, 220, "guitar.wav")

	asAmp := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name": "sketch_preset",
		"arguments": map[string]any{
			"file": file, "input": "amp", "ir_only": true, "output_dir": dir, "name": "Amp Take",
		},
	}))
	asDI := resultText(t, rpc(t, server, 2, "tools/call", map[string]any{
		"name": "sketch_preset",
		"arguments": map[string]any{
			"file": file, "input": "di", "ir_only": true, "output_dir": dir, "name": "DI Take",
		},
	}))

	mustContain(t, asAmp, "11 EPB II Hi-Lead")
	mustContain(t, asDI, "11 EPB II Clean")
}

// TestIntegrationSketchPresetRefusesAnUnknownCaptureKind guards the input
// argument's boundary.
func TestIntegrationSketchPresetRefusesAnUnknownCaptureKind(t *testing.T) {
	server := newIntegrationServer(t)
	dir := t.TempDir()

	answer := rpc(t, server, 1, "tools/call", map[string]any{
		"name": "sketch_preset",
		"arguments": map[string]any{
			"file": writeSketchFixture(t, dir), "input": "stage", "ir_only": true,
		},
	})
	mustContain(t, resultText(t, answer), "unknown input kind")
}

// The library is how a caller with no recording starts: search it by what the
// music is, then apply one entry to a device.
func TestIntegrationRecipeLibrarySearchesAndApplies(t *testing.T) {
	server := newIntegrationServer(t)

	list := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name":      "recipe",
		"arguments": map[string]any{"action": "list", "words": []string{"ambient"}},
	}))
	mustContain(t, list, `"Ambient Wash"`)
	if strings.Contains(list, "Classic Crunch") {
		t.Fatalf("list for ambient returned a rock recipe:\n%s", list)
	}

	dir := t.TempDir()
	applied := resultText(t, rpc(t, server, 2, "tools/call", map[string]any{
		"name": "recipe",
		"arguments": map[string]any{
			"action": "apply", "name": "High Gain Lead", "target_device": "gigboard", "output_dir": dir,
		},
	}))
	mustContain(t, applied, `"intermediate"`, `"device_file"`, "no recording to set the tone from", `"highgain"`)
}

func TestIntegrationRecipeNamesTheNameItCouldNotFind(t *testing.T) {
	server := newIntegrationServer(t)

	answer := rpc(t, server, 1, "tools/call", map[string]any{
		"name":      "recipe",
		"arguments": map[string]any{"action": "show", "name": "No Such Tone"},
	})
	result, ok := answer["result"].(map[string]any)
	if !ok {
		t.Fatalf("no result in %v", answer)
	}
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("show for a missing recipe answered %v, want an error", result)
	}
	mustContain(t, resultText(t, answer), "No Such Tone")
}
