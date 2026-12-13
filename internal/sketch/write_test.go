package sketch

import (
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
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

// TestWriteStopsAtTheDraftForALegacyTHR: the legacy THR10 keeps no preset file
// of the kind this tool writes, and planning its draft as a THR-II used to fail
// with "no amp block could be placed". It stops at the neutral preset instead,
// and says so.
func TestWriteStopsAtTheDraftForALegacyTHR(t *testing.T) {
	dir := t.TempDir()
	result := sketchOf(t, "thr10", "Riff")

	written, err := Write(result, dir, "thr10", "", false)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}

	if written.DeviceFile != "" {
		t.Fatalf("device file = %q, want none: the THR10 takes no preset file", written.DeviceFile)
	}
	if !strings.Contains(strings.Join(written.NotCarried, " "), "no preset file") {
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

// What the recording measured has to reach the device itself: the time on the
// free-time face of the knob, the repeat level as the fraction it describes, the
// room decay on the reverb's own time knob. Reading the written file back is the
// only proof that needs no trust in the report.
func TestAMeasuredEffectReachesTheDevice(t *testing.T) {
	dir := t.TempDir()
	result := sketchOf(t, "gigboard", "Riff")

	written, err := Write(result, dir, convert.DeviceGigboard, "", false)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	summary := decodeRig(t, written.DeviceFile)

	if got := knobOf(summary, "AIR Delay", "Delay"); got != 380.0 {
		t.Fatalf("AIR Delay time = %v, want the measured 380 ms", got)
	}
	if got := knobOf(summary, "AIR Delay", "Feedback"); math.Abs(percent(got)-50.1) > 1 {
		t.Fatalf("AIR Delay feedback = %v, want about 50 percent for minus 6 dB per repeat", got)
	}
	if got := knobOf(summary, "AIR Reverb", "Time"); got != 1.2 {
		t.Fatalf("AIR Reverb time = %v, want the measured 1.2 s", got)
	}
	if got := knobOf(summary, "Tremolo", "Rate"); got != 5.0 {
		t.Fatalf("Tremolo rate = %v, want the measured 5 Hz", got)
	}
}

// percent reads a written knob as a number, whichever numeric type it came back
// as.
func percent(value any) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	}
	return -1
}

// knobOf is one written knob's value in the rig, and zero when the module or the
// knob is absent.
func knobOf(summary rig.Summary, module, key string) float64 {
	for _, m := range summary.Modules {
		if m.Name == module {
			return percent(m.Params[key])
		}
	}
	return 0
}

// decodeRig reads the device file the draft was written to.
func decodeRig(t *testing.T, path string) rig.Summary {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var file rig.RigFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	summary, err := rig.Describe(&file)
	if err != nil {
		t.Fatalf("describe %s: %v", path, err)
	}
	return summary
}

// TestWritingToAModelIdWritesItsFamily (2026-12-10): `guitar-modeler-mcp device list` offers
// models, not only families, so a draft for "ge100pro" must write the file the
// writer speaks for the Mooer family instead of being refused after the draft
// said it could.
func TestWritingToAModelIdWritesItsFamily(t *testing.T) {
	dir := t.TempDir()
	result := sketchOf(t, "ge100pro", "Riff")

	written, err := Write(result, dir, "ge100pro", "", false)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !strings.HasSuffix(written.DeviceFile, ".mo") {
		t.Fatalf("device file = %q, want a Mooer .mo", written.DeviceFile)
	}
	if _, err := os.Stat(written.DeviceFile); err != nil {
		t.Fatalf("device file %q: %v", written.DeviceFile, err)
	}
}
