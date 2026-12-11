package recipes

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

// TestEveryPresetWeHaveCrossesToEveryDevice: the shelf is a bridge, so a preset
// harvested off one device drafts onto each of them. Notes may say a block was
// left out - what must not happen is a preset that cannot be written at all.
func TestEveryPresetWeHaveCrossesToEveryDevice(t *testing.T) {
	fixtures := []string{
		"../../internal/gp200/testdata/factory-50s-plexi.prst",
		"../../internal/mooer/testdata/ge200-lead.mo",
		"../../internal/mooer/testdata/ge200-clean.mo",
		"../../internal/thr/testdata/dled crunch 4.3.thrl6p",
	}
	for _, path := range fixtures {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("the fixture %s is missing: %v", path, err)
		}
		source := convert.SourceDevice(path)
		preset, err := convert.Read(source, path, "")
		if err != nil {
			t.Fatalf("read %s: %v", filepath.Base(path), err)
		}
		entry, err := Harvest(preset, source, preset.Name)
		if err != nil {
			t.Fatalf("harvest %s: %v", filepath.Base(path), err)
		}
		for _, device := range []string{"gigboard", "gp200", "thr", "ge150", "wazaair", "quad-cortex"} {
			result, err := Draft(entry, nil, device, "crossed")
			if err != nil {
				t.Errorf("%s onto %s: %v", filepath.Base(path), device, err)
				continue
			}
			if err := result.Preset.Validate(); err != nil {
				t.Errorf("%s onto %s is not a valid chain: %v", filepath.Base(path), device, err)
			}
		}
	}
}

// place is where a draft is made and written: the catalog a draft is drawn from,
// the target the file is written for, and the unit that target needs.
type place struct {
	draftAs, target, model string
	// readAs is the source a decoder is asked for; a Mooer file names its own unit.
	readAs string
}

// TestEveryDraftSurvivesTheFileItsDeviceWrites: a crossed preset is only delivered
// when the device can read back the file it was given, so each draft is written and
// decoded again. The Quad Cortex takes no file and is left out on purpose.
func TestEveryDraftSurvivesTheFileItsDeviceWrites(t *testing.T) {
	path := "../../internal/gp200/testdata/factory-50s-plexi.prst"
	source := convert.SourceDevice(path)
	preset, err := convert.Read(source, path, "")
	if err != nil {
		t.Fatalf("read %s: %v", filepath.Base(path), err)
	}
	entry, err := Harvest(preset, source, preset.Name)
	if err != nil {
		t.Fatalf("harvest %s: %v", filepath.Base(path), err)
	}
	dir := t.TempDir()
	for _, where := range []place{
		{"gigboard", "gigboard", "", "gigboard"},
		{"gp200", "gp200", "", "gp200"},
		{"thr", "thr", "", "thr"},
		{"ge150", "mooer", "ge150", "mooer"},
		{"wazaair", "wazaair", "", "wazaair"},
	} {
		assertSurvivesTheFile(t, entry, where, dir)
	}
}

// TestEveryRecipeInTheShelfReachesEveryDevice: writing a recipe down once is the
// point of the shelf, so each shipped entry is drawn for every device that takes
// a file, checked as a playable chain, written in that device's own format and
// read back with its own decoder. A contribution that cannot travel fails here
// rather than in somebody's editor, and an idea only travels because a recipe
// names the hardware or the numbers rather than one device's model.
func TestEveryRecipeInTheShelfReachesEveryDevice(t *testing.T) {
	entries, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	written := 0
	for _, entry := range entries {
		for _, info := range devices.All() {
			if !info.FileExchange {
				continue
			}
			family, model := devices.WriteTarget(info.Name, "")
			place := place{draftAs: info.Name, target: family, model: model, readAs: family}
			assertSurvivesTheFile(t, entry, place, t.TempDir())
			written++
		}
	}
	if written < len(entries) {
		t.Fatalf("%d recipes reached %d devices, want each on every device that takes a file",
			len(entries), written)
	}
}

// assertSurvivesTheFile drafts onto one device, writes the file it takes, and
// reads that file back with the device's own decoder.
func assertSurvivesTheFile(t *testing.T, entry Entry, where place, dir string) {
	t.Helper()
	result, err := Draft(entry, nil, where.draftAs, "crossed")
	if err != nil {
		t.Fatalf("%q onto the %s: %v", entry.Name, where.target, err)
	}
	if err := result.Preset.Validate(); err != nil {
		t.Fatalf("%q onto the %s is not a playable chain: %v", entry.Name, where.target, err)
	}
	written, err := sketch.Write(result, dir, where.target, where.model, false)
	if err != nil {
		t.Fatalf("write the %s preset for %q: %v", where.target, entry.Name, err)
	}
	if written.DeviceFile == "" {
		t.Fatalf("the %s takes a file, so the draft should leave one", where.target)
	}
	back, err := convert.Read(where.readAs, written.DeviceFile, "")
	if err != nil {
		t.Fatalf("the %s should read back what it was given: %v", where.target, err)
	}
	if len(back.Blocks()) == 0 {
		t.Errorf("the %s file decodes to no blocks", where.target)
	}
}
