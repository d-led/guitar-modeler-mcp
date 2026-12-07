package sketch

import (
	"os"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

func TestWritePutsTheDraftAndTheDeviceFileTogether(t *testing.T) {
	dir := t.TempDir()
	result := sketchOf(t, "gigboard", "Riff")

	written, err := Write(result, dir, convert.DeviceGigboard, "", false)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}

	if _, err := xchange.ReadFile(written.Intermediate); err != nil {
		t.Fatalf("the neutral draft does not read back: %v", err)
	}
	if written.DeviceFile == "" {
		t.Fatal("no device file for a device this tool writes")
	}
	if _, err := os.Stat(written.DeviceFile); err != nil {
		t.Fatalf("device file %q: %v", written.DeviceFile, err)
	}
	if len(written.Notes) == 0 {
		t.Fatal("the assumptions behind the draft were not carried into the report")
	}
}

func TestWriteKeepsTheDraftAloneWhenTheDeviceTakesNoFile(t *testing.T) {
	dir := t.TempDir()
	result := sketchOf(t, "quad-cortex", "Riff")

	written, err := Write(result, dir, convert.DeviceQC, "", false)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}

	if written.DeviceFile != "" {
		t.Fatalf("device file = %q, want none: the Quad Cortex takes presets through Cortex Cloud", written.DeviceFile)
	}
	if !strings.Contains(strings.Join(written.NotCarried, " "), "Cortex Cloud") {
		t.Fatalf("not carried = %v, want the reason the draft stops here", written.NotCarried)
	}
}

func TestWriteIRDownWritesNoDeviceFile(t *testing.T) {
	dir := t.TempDir()
	result := sketchOf(t, "gigboard", "Riff")

	written, err := Write(result, dir, convert.DeviceGigboard, "", true)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}

	if written.DeviceFile != "" {
		t.Fatalf("device file = %q, want none for a draft only", written.DeviceFile)
	}
}

// sketchOf drafts a driven sound for a catalog device.
func sketchOf(t *testing.T, device, name string) Result {
	t.Helper()
	result, err := FromProfile(drivenReverb(), device, name)
	if err != nil {
		t.Fatalf("FromProfile(%s): %v", device, err)
	}
	return result
}
