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

	"github.com/tphakala/go-wav"
	"github.com/tphakala/go-wav/pcm"
)

// writeToneWAV writes a short 16-bit mono tone, the smallest fixture the
// analyzer accepts.
func writeToneWAV(t *testing.T) string {
	t.Helper()
	return write16BitTone(t, 110, 0.5)
}

// write16BitTone writes one second of a mono tone as 16-bit PCM.
func write16BitTone(t *testing.T, hz, amplitude float64) string {
	t.Helper()
	samples := toneSamples(hz, amplitude)
	raw := make([]byte, len(samples)*2)
	for i, sample := range samples {
		binary.LittleEndian.PutUint16(raw[i*2:], uint16(int16(math.Round(sample*32767))))
	}

	path := filepath.Join(t.TempDir(), "tone.wav")
	writeWAV(t, path, pcm.Config{SampleRate: 44100, Channels: 1, BitDepth: 16}, raw)
	return path
}

// writeFloatToneAt writes one second of a mono tone as 32-bit float, the
// format a DAW bounces to, so a level change is exact rather than limited by
// the quantization floor.
func writeFloatToneAt(t *testing.T, hz, amplitude float64) string {
	t.Helper()
	samples := toneSamples(hz, amplitude)
	raw := make([]byte, len(samples)*4)
	for i, sample := range samples {
		binary.LittleEndian.PutUint32(raw[i*4:], math.Float32bits(float32(sample)))
	}

	path := filepath.Join(t.TempDir(), "tone-float.wav")
	writeWAV(t, path, pcm.Config{SampleRate: 44100, Channels: 1, BitDepth: 32, Format: wav.SampleFormatFloat}, raw)
	return path
}

// toneSamples is one second of a harmonic tone: a fundamental with its
// harmonics falling at 1/h, so the shape measurements have something above the
// noise floor to read.
func toneSamples(hz, amplitude float64) []float64 {
	const rate = 44100
	samples := make([]float64, rate)
	for h := 1; float64(h)*hz < rate/2; h++ {
		for i := range samples {
			samples[i] += math.Sin(2*math.Pi*hz*float64(h)*float64(i)/rate) / float64(h)
		}
	}
	peak := 0.0
	for _, sample := range samples {
		peak = math.Max(peak, math.Abs(sample))
	}
	for i := range samples {
		samples[i] *= amplitude / peak
	}
	return samples
}

// writeWAV encodes raw samples and fails the test on any error.
func writeWAV(t *testing.T, path string, config pcm.Config, raw []byte) {
	t.Helper()
	var buffer bytes.Buffer
	if err := pcm.EncodeInterleaved(&buffer, config, raw); err != nil {
		t.Fatalf("encode fixture: %v", err)
	}
	if err := os.WriteFile(path, buffer.Bytes(), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
}

// writeCentredStereoAt writes one second of a floated stereo tone that both
// sides play identically: it sits in the middle, so the side channel is silent.
func writeCentredStereoAt(t *testing.T, hz, amplitude float64) string {
	t.Helper()
	samples := toneSamples(hz, amplitude)
	raw := make([]byte, len(samples)*8)
	for i, sample := range samples {
		encoded := math.Float32bits(float32(sample))
		binary.LittleEndian.PutUint32(raw[i*8:], encoded)
		binary.LittleEndian.PutUint32(raw[i*8+4:], encoded)
	}

	path := filepath.Join(t.TempDir(), "centred.wav")
	writeWAV(t, path, pcm.Config{SampleRate: 44100, Channels: 2, BitDepth: 32, Format: wav.SampleFormatFloat}, raw)
	return path
}

// writeBurstTone writes one second of mono audio that plays for half of it and
// is digital silence after, so a window can be shown to skip the playing part.
func writeBurstTone(t *testing.T) string {
	t.Helper()
	samples := toneSamples(220, 0.5)
	samples = append(samples, make([]float64, len(samples))...)
	raw := make([]byte, len(samples)*2)
	for i, sample := range samples {
		binary.LittleEndian.PutUint16(raw[i*2:], uint16(int16(math.Round(sample*32767))))
	}

	path := filepath.Join(t.TempDir(), "burst.wav")
	writeWAV(t, path, pcm.Config{SampleRate: 44100, Channels: 1, BitDepth: 16}, raw)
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
