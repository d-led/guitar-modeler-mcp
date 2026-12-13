package convert

import (
	"path/filepath"
	"strings"
	"testing"

	mooerdevice "github.com/d-led/guitar-modeler-mcp/internal/mooer"
)

// TestTheTwoHeadsSecondTimeTravels: the GE200 and the classic GE150 both keep a
// second head's time, so the 640 ms the GE200 holds has to reach the other device's
// TIME B knob - it is a value the target has a home for, not one it lacks.
func TestTheTwoHeadsSecondTimeTravels(t *testing.T) {
	dir := t.TempDir()
	source := mooerTwoHeadFixture(t, dir)

	result, err := Convert(DeviceMooer, DeviceMooer, source, dir, "GE150", "")
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}

	written := readMooerFile(t, "GE150", result.Path)
	if written.Delay.TimeMS != 350 || written.Delay.TimeBMS != 640 {
		t.Fatalf("times = %d and %d, want the 350 and 640 ms the GE200 held",
			written.Delay.TimeMS, written.Delay.TimeBMS)
	}
}

// TestTheSecondTimeTravelsToTheGE100Pro: that device's own catalogue gives its dual
// delay six knobs, so the second head's time has a home there too and the report must
// not name it as lost.
func TestTheSecondTimeTravelsToTheGE100Pro(t *testing.T) {
	dir := t.TempDir()
	source := mooerTwoHeadFixture(t, dir)

	result, err := Convert(DeviceMooer, DeviceMooer, source, dir, "ge100pro", "")
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if written := readMooerFile(t, "ge100pro", result.Path); written.Delay.TimeBMS != 640 {
		t.Fatalf("second head's time = %d, want the 640 ms the GE200 held", written.Delay.TimeBMS)
	}
	if dropped := droppedFrom(result, "DUAL DELAY"); mentions(dropped, "time b") {
		t.Fatalf("dropped = %v, want the second head's time to travel", dropped)
	}
}

// TestTheSecondTimeIsReportedWhereItCannotLand: the GE150 Pro's record keeps one time
// and says nothing about a second head, so that value is named among what did not
// travel rather than vanishing.
func TestTheSecondTimeIsReportedWhereItCannotLand(t *testing.T) {
	dir := t.TempDir()
	source := mooerTwoHeadFixture(t, dir)

	result, err := Convert(DeviceMooer, DeviceMooer, source, dir, "ge150pro", "")
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if dropped := droppedFrom(result, "DUAL DELAY"); !mentions(dropped, "time b") {
		t.Fatalf("dropped = %v, want the second head's time named among them", dropped)
	}
}

// mooerTwoHeadFixture writes a GE200 preset whose delay is the two-head model, with a
// time of its own for each head.
func mooerTwoHeadFixture(t *testing.T, dir string) string {
	t.Helper()
	d, ok := mooerdevice.ModelByName("GE200")
	if !ok {
		t.Fatal("GE200 missing")
	}
	preset, err := d.BuildPreset(mooerdevice.Spec{
		Name: "Two Heads",
		Amp:  d.Amps[0].Name,
		FX: []mooerdevice.FXSpec{{
			Module: "delay", Type: "DUAL DELAY", Enabled: true,
			Params: mooerdevice.Params{"time_ms": 350, "time_b_ms": 640},
		}},
	})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}
	path := filepath.Join(dir, "two-heads.mo")
	if err := mooerdevice.WriteMOFile(d, path, preset); err != nil {
		t.Fatalf("write: %v", err)
	}
	return path
}

func readMooerFile(t *testing.T, model, path string) mooerdevice.Preset {
	t.Helper()
	d, ok := mooerdevice.ModelByName(model)
	if !ok {
		t.Fatalf("%s missing", model)
	}
	preset, err := mooerdevice.ReadMOFile(d, path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return preset
}

// droppedFrom is what a block's plan entry says did not travel.
func droppedFrom(result Result, block string) []string {
	for _, entry := range result.Plan.Entries {
		if entry.Block == block {
			return entry.Dropped
		}
	}
	return nil
}

func mentions(lines []string, want string) bool {
	for _, line := range lines {
		if strings.Contains(strings.ToLower(line), strings.ToLower(want)) {
			return true
		}
	}
	return false
}
