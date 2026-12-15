package cmd

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/tphakala/go-wav/pcm"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// `sketch` is the one command that starts from a recording rather than from
// another preset, so what a user gets must be both files: the neutral draft and,
// where the device takes a file, that device's preset.
func TestSketchWritesTheDraftTheNameItWasGiven(t *testing.T) {
	report, draft := sketchGigboard(t)

	if filepath.Dir(report.Intermediate) != filepath.Dir(report.DeviceFile) {
		t.Fatalf("draft in %q, device file in %q, want them side by side",
			report.Intermediate, report.DeviceFile)
	}
	if draft.Name != "Take One" || draft.Source != sketch.Source {
		t.Fatalf("draft = %q from %q, want the name asked for and the sketch source", draft.Name, draft.Source)
	}
	if len(draft.Blocks()) == 0 {
		t.Fatal("the draft has no blocks")
	}
	if len(report.Notes) == 0 {
		t.Fatal("a draft from a recording always rests on some assumption, and none was reported")
	}
}

func TestTheDraftedAmpReachesTheDeviceFile(t *testing.T) {
	report, _ := sketchGigboard(t)

	file, err := readRigFile(report.DeviceFile)
	if err != nil {
		t.Fatalf("read the written rig: %v", err)
	}
	summary, err := rig.Describe(file)
	if err != nil {
		t.Fatalf("describe the written rig: %v", err)
	}
	if !moduleNamed(summary, "Amp") {
		t.Fatalf("modules = %+v, want the draft's amp on the device", summary.Modules)
	}
}

// sketchGigboard runs the command on a synthetic take and returns what it
// printed and the draft it wrote.
func sketchGigboard(t *testing.T) (sketchReport, xchange.Preset) {
	t.Helper()
	dir := t.TempDir()
	take := writeSketchWAV(t, dir)

	out, err := runCLIOutput("sketch", take, "--device", "gigboard", "--out", dir, "--name", "Take One")
	if err != nil {
		t.Fatalf("sketch: %v", err)
	}
	report := decodeSketchReport(t, out)
	draft, err := xchange.ReadFile(report.Intermediate)
	if err != nil {
		t.Fatalf("read the draft: %v", err)
	}
	return report, draft
}

// moduleNamed reports whether the written rig has a module of a type, which is
// how a device names an amp, a cab or an effect.
func moduleNamed(summary rig.Summary, name string) bool {
	for _, module := range summary.Modules {
		if module.Name == name {
			return true
		}
	}
	return false
}

func TestSketchRefusesAnUnknownCaptureKind(t *testing.T) {
	dir := t.TempDir()
	take := writeSketchWAV(t, dir)

	if _, err := runCLIOutput("sketch", take, "--input", "stage", "--out", dir); err == nil {
		t.Fatal("--input stage was accepted, want the capture kind refused")
	}
}

func TestSketchIROnlyWritesNoDevicePreset(t *testing.T) {
	dir := t.TempDir()
	take := writeSketchWAV(t, dir)

	out, err := runCLIOutput("sketch", take, "--out", dir, "--ir-only")
	if err != nil {
		t.Fatalf("sketch --ir-only: %v", err)
	}
	report := decodeSketchReport(t, out)

	if report.DeviceFile != "" {
		t.Fatalf("device file = %q, want none with --ir-only", report.DeviceFile)
	}
	if _, err := xchange.ReadFile(report.Intermediate); err != nil {
		t.Fatalf("read the draft: %v", err)
	}
}

func TestSketchStopsAtTheDraftForADeviceThatTakesNoFile(t *testing.T) {
	dir := t.TempDir()
	take := writeSketchWAV(t, dir)

	out, err := runCLIOutput("sketch", take, "--device", "quad-cortex", "--out", dir)
	if err != nil {
		t.Fatalf("sketch: %v", err)
	}
	if report := decodeSketchReport(t, out); report.DeviceFile != "" {
		t.Fatalf("device file = %q, want none: the Quad Cortex takes presets through Cortex Cloud", report.DeviceFile)
	}
}

// decodeSketchReport reads what the command printed.
func decodeSketchReport(t *testing.T, out string) sketchReport {
	t.Helper()
	var report sketchReport
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("sketch printed %q, which is not a report: %v", out, err)
	}
	return report
}

// writeSketchWAV writes a 3 s harmonic tone as a 16-bit mono WAV: the shape the
// analysis expects from a solo instrument, and nothing more.
func writeSketchWAV(t *testing.T, dir string) string {
	t.Helper()
	const rate, seconds = 44100, 3
	samples := make([]float64, rate*seconds)
	for i := range samples {
		position := float64(i) / rate
		value := 0.0
		for harmonic := 1; harmonic <= 8; harmonic++ {
			value += math.Sin(2*math.Pi*110*float64(harmonic)*position) / float64(harmonic)
		}
		samples[i] = 0.15 * value
	}

	raw := make([]byte, len(samples)*2)
	for i, sample := range samples {
		binary.LittleEndian.PutUint16(raw[i*2:], uint16(int16(math.Round(math.Max(-1, math.Min(1, sample))*32767))))
	}
	var buffer bytes.Buffer
	if err := pcm.EncodeInterleaved(&buffer, pcm.Config{SampleRate: rate, Channels: 1, BitDepth: 16}, raw); err != nil {
		t.Fatalf("encode the fixture: %v", err)
	}
	path := filepath.Join(dir, "take.wav")
	if err := os.WriteFile(path, buffer.Bytes(), 0o600); err != nil {
		t.Fatalf("write the fixture: %v", err)
	}
	return path
}
