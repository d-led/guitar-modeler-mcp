package cmd

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tphakala/go-wav/pcm"
)

// writeToneWAV writes a short 16-bit mono tone, the smallest fixture the
// analyzer accepts.
func writeToneWAV(t *testing.T) string {
	t.Helper()
	const rate, seconds, hz = 44100, 1.0, 110.0
	samples := make([]float64, int(rate*seconds))
	for i := range samples {
		samples[i] = 0.5 * math.Sin(2*math.Pi*hz*float64(i)/rate)
	}
	raw := make([]byte, len(samples)*2)
	for i, sample := range samples {
		binary.LittleEndian.PutUint16(raw[i*2:], uint16(int16(math.Round(sample*32767))))
	}

	var buffer bytes.Buffer
	config := pcm.Config{SampleRate: rate, Channels: 1, BitDepth: 16}
	if err := pcm.EncodeInterleaved(&buffer, config, raw); err != nil {
		t.Fatalf("encode fixture: %v", err)
	}

	path := filepath.Join(t.TempDir(), "tone.wav")
	if err := os.WriteFile(path, buffer.Bytes(), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return path
}

// decodeOutput decodes a command's JSON answer into a generic map.
func decodeOutput(t *testing.T, out string) map[string]any {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatalf("output is not a JSON object: %v\n%s", err, out)
	}
	return decoded
}

// Analyzing a sample costs seconds, so the cost itself is a question the
// command answers on its own.
func TestAnalyzeEstimatesTheWorkBeforeRunning(t *testing.T) {
	out, err := runCLIOutput("analyze", writeToneWAV(t), "--estimate-only")
	if err != nil {
		t.Fatalf("analyze --estimate-only: %v", err)
	}

	estimate := decodeOutput(t, out)
	if _, ok := estimate["estimated_seconds"]; !ok {
		t.Fatalf("estimate has no estimated_seconds: %s", out)
	}
	if _, ok := estimate["register"]; ok {
		t.Fatalf("--estimate-only analysed the sample instead of estimating it: %s", out)
	}
}

// The shape of a take (its level timeline and where it stops) is reported
// without measuring a tone.
func TestAnalyzeDescribesTheRecordingShape(t *testing.T) {
	out, err := runCLIOutput("analyze", writeToneWAV(t), "--describe")
	if err != nil {
		t.Fatalf("analyze --describe: %v", err)
	}

	described := decodeOutput(t, out)
	if _, ok := described["timeline"]; !ok {
		t.Fatalf("describe has no timeline: %s", out)
	}
	if duration, _ := described["duration_seconds"].(float64); duration <= 0 {
		t.Fatalf("describe reports duration %v, want the sample's own length: %s", duration, out)
	}
}

// A capture kind the analyzer does not know is a caller mistake, and the error
// has to name the ones it accepts.
func TestAnalyzeRefusesAnUnknownInputKind(t *testing.T) {
	_, err := runCLIOutput("analyze", writeToneWAV(t), "--input", "studio")
	if err == nil {
		t.Fatal("analyze accepted an unknown input kind")
	}
	for _, want := range []string{"studio", "di", "amp", "mic", "mix"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not name %q: %v", want, err)
		}
	}
}

// The two derived answers read the measured profile differently: one names the
// rig the sample implies, the other the front-panel knobs with their reasons.
func TestAnalyzeAnswersWithTheDerivedViews(t *testing.T) {
	sample := writeToneWAV(t)

	recipe, err := runCLIOutput("analyze", sample, "--recipe")
	if err != nil {
		t.Fatalf("analyze --recipe: %v", err)
	}
	if _, ok := decodeOutput(t, recipe)["ingredients"]; !ok {
		t.Fatalf("recipe has no ingredients: %s", recipe)
	}

	knobs, err := runCLIOutput("analyze", sample, "--suggest")
	if err != nil {
		t.Fatalf("analyze --suggest: %v", err)
	}
	suggestion := decodeOutput(t, knobs)
	if _, ok := suggestion["knobs"]; !ok {
		t.Fatalf("suggestion has no knobs: %s", knobs)
	}
	if _, ok := suggestion["devices"]; !ok {
		t.Fatalf("suggestion has no per-device view: %s", knobs)
	}
}
