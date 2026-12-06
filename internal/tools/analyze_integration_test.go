package tools

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/tphakala/go-wav/pcm"
)

func TestIntegrationAnalyzeAudioReturnsProfileAndRecipe(t *testing.T) {
	server := newIntegrationServer(t)
	file := writeAnalysisFixture(t)

	profile := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name":      "analyze_audio",
		"arguments": map[string]any{"file": file, "input": "di"},
	}))
	mustContain(t, profile, `"instrument"`, `"f0_median_hz"`, `"tone"`, `"stereo"`)

	recipe := resultText(t, rpc(t, server, 2, "tools/call", map[string]any{
		"name":      "analyze_audio",
		"arguments": map[string]any{"file": file, "input": "di", "recipe": true},
	}))
	mustContain(t, recipe, `"gain_class"`, `"ingredients"`, `"uncertain"`)

	estimate := resultText(t, rpc(t, server, 3, "tools/call", map[string]any{
		"name":      "analyze_audio",
		"arguments": map[string]any{"file": file, "estimate_only": true},
	}))
	mustContain(t, estimate, `"estimated_seconds"`, `"pitch_frames"`)
}

func TestIntegrationAnalyzeAudioSuggestsKnobsPerDevice(t *testing.T) {
	server := newIntegrationServer(t)
	file := writeAnalysisFixture(t)

	suggestion := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name":      "analyze_audio",
		"arguments": map[string]any{"file": file, "input": "di", "suggest": true},
	}))
	mustContain(t, suggestion, `"knobs"`, `"devices"`, `"caveats"`, `"gigboard"`, `"thr"`, `"ge150"`)

	// A device without a sweepable mid must be told so, not handed a mid_hz it
	// has nowhere to put.
	var parsed struct {
		Devices []struct {
			Device  string         `json:"device"`
			Knobs   map[string]int `json:"knobs"`
			Dropped []string       `json:"dropped"`
		} `json:"devices"`
	}
	if err := json.Unmarshal([]byte(suggestion), &parsed); err != nil {
		t.Fatalf("parse suggestion: %v", err)
	}
	for _, device := range parsed.Devices {
		_, hasMidHz := device.Knobs["mid_hz"]
		if device.Device == "gigboard" && !hasMidHz {
			t.Errorf("gigboard lost mid_hz: %v", device.Knobs)
		}
		if device.Device != "gigboard" && hasMidHz {
			t.Errorf("%s was handed mid_hz, which it has no control for", device.Device)
		}
	}
}

func TestIntegrationAnalyzeAudioRefusesOverBudget(t *testing.T) {
	server := newIntegrationServer(t)
	file := writeAnalysisFixture(t)

	resp := rpc(t, server, 1, "tools/call", map[string]any{
		"name":      "analyze_audio",
		"arguments": map[string]any{"file": file, "max_seconds": 0.001},
	})
	if isErr, _ := resp["result"].(map[string]any)["isError"].(bool); !isErr {
		t.Fatalf("over-budget sample should be refused, got: %v", resp)
	}
	mustContain(t, resultText(t, resp), "budget")
}

func TestIntegrationAnalyzeAudioRejectsUnknownInput(t *testing.T) {
	server := newIntegrationServer(t)
	file := writeAnalysisFixture(t)

	resp := rpc(t, server, 1, "tools/call", map[string]any{
		"name":      "analyze_audio",
		"arguments": map[string]any{"file": file, "input": "stage"},
	})
	if isErr, _ := resp["result"].(map[string]any)["isError"].(bool); !isErr {
		t.Fatalf("unknown input kind should be refused, got: %v", resp)
	}
	mustContain(t, resultText(t, resp), "unknown input kind")
}

// writeAnalysisFixture writes a 0.5 s 220 Hz mono WAV.
func TestIntegrationCompareAudioNullTestsTheSameTake(t *testing.T) {
	server := newIntegrationServer(t)
	file := writeAnalysisFixture(t)

	answer := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name":      "compare_audio",
		"arguments": map[string]any{"file_a": file, "file_b": file, "input": "di"},
	}))
	var comparison struct {
		Same     bool `json:"same"`
		Compared int  `json:"compared"`
	}
	if err := json.Unmarshal([]byte(answer), &comparison); err != nil {
		t.Fatalf("parse comparison: %v\n%s", err, answer)
	}
	if !comparison.Same || comparison.Compared == 0 {
		t.Fatalf("a file did not null-test against itself: %s", answer)
	}
}

func writeAnalysisFixture(t *testing.T) string {
	t.Helper()
	const (
		sampleRate = 44100
		frames     = sampleRate / 2
	)
	raw := make([]byte, frames*2)
	for i := 0; i < frames; i++ {
		sample := int16(math.Round(math.Sin(2*math.Pi*220*float64(i)/float64(sampleRate)) * 20000))
		binary.LittleEndian.PutUint16(raw[i*2:], uint16(sample))
	}

	var buffer bytes.Buffer
	config := pcm.Config{SampleRate: sampleRate, Channels: 1, BitDepth: 16}
	if err := pcm.EncodeInterleaved(&buffer, config, raw); err != nil {
		t.Fatalf("encode fixture: %v", err)
	}
	path := filepath.Join(t.TempDir(), "tone.wav")
	if err := os.WriteFile(path, buffer.Bytes(), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return path
}
