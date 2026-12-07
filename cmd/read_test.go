package cmd

import (
	"encoding/json"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// `read` is the counterpart of every writer: whatever a device stores, the
// neutral form says what it holds, in the units the rest of the tool speaks.
func TestReadGivesBackWhatTheWriterStored(t *testing.T) {
	dir := t.TempDir()

	written, err := runCLIOutput("configure", "--device", "gigboard", "--gain", "crunch",
		"--echo", "in tempo", "--division", "dotted eighth", "--bpm", "96", "--out", dir)
	if err != nil {
		t.Fatalf("configure: %v", err)
	}
	report := decodeSketchReport(t, written)

	preset := readPreset(t, report.DeviceFile)
	if preset.TempoBPM != 96 {
		t.Errorf("the tempo survived the write and not the read: %g", preset.TempoBPM)
	}
	if got := valueOf(t, preset, "time"); got != 469 {
		t.Errorf("a dotted eighth at 96 bpm is 469 ms, read back %g", got)
	}
}

// TestReadTakesAnyFormat: the file's extension names the device, so one command
// reads every device this tool writes.
func TestReadTakesAnyFormat(t *testing.T) {
	dir := t.TempDir()

	written, err := runCLIOutput("configure", "--device", "thr", "--gain", "clean",
		"--echo", "in tempo", "--division", "eighth note", "--bpm", "120", "--out", dir)
	if err != nil {
		t.Fatalf("configure for the THR: %v", err)
	}
	report := decodeSketchReport(t, written)

	preset := readPreset(t, report.DeviceFile)
	if preset.Source != "thr" {
		t.Errorf("the preset should say where it was read from, got %q", preset.Source)
	}
	if got := valueOf(t, preset, "time"); got != 250 {
		t.Errorf("an eighth note at 120 bpm is 250 ms, read back %g", got)
	}
}

// readPreset runs `read` on a file and decodes the neutral preset it prints.
func readPreset(t *testing.T, path string) xchange.Preset {
	t.Helper()
	out, err := runCLIOutput("read", path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var preset xchange.Preset
	if err := json.Unmarshal([]byte(out), &preset); err != nil {
		t.Fatalf("the read should print a neutral preset: %v\n%s", err, out)
	}
	return preset
}

// valueOf finds one canonical parameter anywhere in the chain, so a test names
// the number it cares about rather than the model the device calls it by.
func valueOf(t *testing.T, preset xchange.Preset, canonical string) float64 {
	t.Helper()
	for _, block := range preset.Blocks() {
		for _, param := range block.Params {
			if param.Canonical == canonical {
				return param.Value
			}
		}
	}
	t.Fatalf("no block carries a %s: %+v", canonical, preset.Blocks())
	return 0
}
