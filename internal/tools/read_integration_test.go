package tools

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// read_preset is the one reader that answers in the neutral form, so an agent
// can look at a file of any format without learning each device's vocabulary.
func TestIntegrationReadPresetGivesTheNeutralForm(t *testing.T) {
	server := newIntegrationServer(t)
	path := writeNeutralChain(t, t.TempDir(), "Readable", ampAndCab()...)

	out := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name":      "read_preset",
		"arguments": map[string]any{"preset_file": path},
	}))

	mustContain(t, out, `"name": "Readable"`, `"source": "ir"`, `"model": "Amp"`, `"role": "cab"`,
		`"version"`)
}

// TestIntegrationReadPresetReadsWhatThisToolWrote: a device file comes back as
// the neutral preset, which is the counterpart of every writer.
func TestIntegrationReadPresetReadsWhatThisToolWrote(t *testing.T) {
	server := newIntegrationServer(t)
	dir := t.TempDir()

	sketched := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name": "sketch_preset",
		"arguments": map[string]any{
			"file": writeSketchFixture(t, dir), "target_device": "gigboard", "name": "Round Trip",
		},
	}))
	deviceFile := deviceFilePath(t, sketched, dir)

	out := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name":      "read_preset",
		"arguments": map[string]any{"preset_file": deviceFile},
	}))

	var preset xchange.Preset
	if err := json.Unmarshal([]byte(out), &preset); err != nil {
		t.Fatalf("the read should print a neutral preset: %v\n%s", err, out)
	}
	if preset.Source != "gigboard" || len(preset.Blocks()) == 0 {
		t.Fatalf("read back %q with %d blocks", preset.Source, len(preset.Blocks()))
	}
}

// deviceFilePath reads the rig path out of a sketch report, so the test follows
// what the tool said rather than guessing the name.
func deviceFilePath(t *testing.T, report, dir string) string {
	t.Helper()
	var written struct {
		DeviceFile string `json:"device_file"`
	}
	if err := json.Unmarshal([]byte(report), &written); err != nil {
		t.Fatalf("the sketch report should be JSON: %v", err)
	}
	if filepath.Dir(written.DeviceFile) != dir {
		t.Fatalf("the device file %q is not in %q", written.DeviceFile, dir)
	}
	return written.DeviceFile
}
