package convert

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	mooerdevice "github.com/d-led/guitar-modeler-mcp/internal/mooer"
)

// A Mooer calls the knob Time and a Gigboard calls it Delay. They are the same
// knob, and a conversion that cannot see that loses the time a recording set.
func TestAMooerDelayTimeReachesTheGigboard(t *testing.T) {
	dir := t.TempDir()
	source := mooerDelayFixture(t, dir)

	result, err := Convert(DeviceMooer, DeviceGigboard, source, dir, "GE150", "")
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}

	summary := decodeRigFile(t, result.Path)
	if got := rigKnob(summary, "Dyn Delay", "Delay"); got != 320 {
		t.Fatalf("Dyn Delay time = %v, want the 320 ms the Mooer held", got)
	}
}

// mooerDelayFixture writes a GE150 preset with a 320 ms delay and a level that
// is half the signal back.
func mooerDelayFixture(t *testing.T, dir string) string {
	t.Helper()
	d, ok := mooerdevice.ModelByName("GE150")
	if !ok {
		t.Fatal("GE150 missing")
	}
	preset, err := d.BuildPreset(mooerdevice.Spec{
		Name: "Delay Seed",
		Amp:  d.Amps[0].Name,
		FX:   []mooerdevice.FXSpec{{Module: "delay", Type: "DIGITAL", Enabled: true, Params: mooerdevice.Params{"time_ms": 320, "feedback": 50}}},
	})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}
	path := filepath.Join(dir, "delay-seed.mo")
	if err := mooerdevice.WriteMOFile(d, path, preset); err != nil {
		t.Fatalf("write: %v", err)
	}
	return path
}

// decodeRigFile reads a written rig's modules.
func decodeRigFile(t *testing.T, path string) rig.Summary {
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

// rigKnob is one written knob, zero when the module or knob is absent.
func rigKnob(summary rig.Summary, module, key string) float64 {
	for _, m := range summary.Modules {
		if m.Name != module {
			continue
		}
		if value, ok := m.Params[key].(float64); ok {
			return value
		}
	}
	return 0
}
