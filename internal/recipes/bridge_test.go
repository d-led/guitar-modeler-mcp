package recipes

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

// TestEveryPresetWeHaveCrossesToEveryDevice: the shelf is a bridge, so a preset
// harvested off one device drafts onto each of them. Notes may say a block was
// left out - what must not happen is a preset that cannot be written at all.
func TestEveryPresetWeHaveCrossesToEveryDevice(t *testing.T) {
	fixtures := []string{
		"../../internal/gp200/testdata/factory-50s-plexi.prst",
		"../../internal/gp200/testdata/user-dark-twin.prst",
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
