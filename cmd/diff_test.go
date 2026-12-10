package cmd

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestDiffNamesAFileThatIsNotARig: diff parses both files as JSON, so a Mooer
// preset reached it as "invalid character", which names the symptom rather than
// the mistake the reader can act on.
func TestDiffNamesAFileThatIsNotARig(t *testing.T) {
	dir := t.TempDir()
	if err := runCLI("design", "--name", "Diff Me", "--amp", "Marshall JCM800", "--out", dir); err != nil {
		t.Fatalf("design: %v", err)
	}
	rig := filepath.Join(dir, "DIFF ME.rig")
	out, err := runCLIOutput("configure", "--device", "ge200", "--gain", "crunch",
		"--room", "hall", "--echo", "wash", "--out", dir)
	if err != nil {
		t.Fatalf("configure: %v", err)
	}
	other := decodeSketchReport(t, out).DeviceFile

	err = runCLI("diff", rig, other)
	if err == nil {
		t.Fatal("diff accepted a Mooer preset")
	}
	if !strings.Contains(err.Error(), ".rig") {
		t.Fatalf("error %q does not say what diff compares", err)
	}
}
