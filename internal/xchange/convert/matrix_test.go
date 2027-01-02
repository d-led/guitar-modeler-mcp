package convert

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gp "github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	mo "github.com/d-led/guitar-modeler-mcp/internal/mooer"
	nx "github.com/d-led/guitar-modeler-mcp/internal/nux"
	mk2 "github.com/d-led/guitar-modeler-mcp/internal/nuxmk2"
	qcdevice "github.com/d-led/guitar-modeler-mcp/internal/qc"
	thrdevice "github.com/d-led/guitar-modeler-mcp/internal/thr"
	wazadevice "github.com/d-led/guitar-modeler-mcp/internal/waza"
)

// writableDevices are the devices a conversion can write, which is every
// device it can also read.
func writableDevices() []string {
	return []string{DeviceGigboard, DeviceMooer, DeviceGP200, DeviceTHR, DeviceWaza, DeviceNUX, DeviceNUXMK2}
}

// The roadmap promises that any pair of the writable devices works, and that a
// Quad Cortex preset can leave the platform. This walks the whole matrix, so a
// pair cannot quietly stop converting.
func TestEveryDevicePairConverts(t *testing.T) {
	dir := t.TempDir()
	seeds := seedPresets(t, dir)
	sources := append(writableDevices(), DeviceQC)

	for _, source := range sources {
		for _, target := range writableDevices() {
			if source == target {
				continue
			}
			t.Run(source+"-to-"+target, func(t *testing.T) {
				out := t.TempDir()

				result, err := Convert(source, target, seeds[source], out, targetModel(target), "")
				if err != nil {
					t.Fatalf("Convert(%s -> %s): %v", source, target, err)
				}
				assertTargetNamed(t, target, result.Target)

				// the target's own decoder reads the file back
				assertTargetReads(t, target, result.Path)

				// and the report names the device it wrote for and where the
				// file went
				text := result.ReportText()
				if !strings.Contains(text, "-> "+result.Target) || !strings.Contains(text, result.Path) {
					t.Fatalf("report does not name the conversion:\n%s", text)
				}
				// the amp is the one block every device has: a tone that loses
				// it did not really travel
				if !strings.Contains(text, "(amp) -> ") {
					t.Fatalf("the amp did not map from %s to %s:\n%s", source, target, text)
				}
			})
		}
	}
}

// assertTargetNamed checks the conversion reports the device it wrote for: the
// device id for a fixed-chain device, and the concrete Mooer model — the ids
// device_list reports — for a Mooer preset, whose file layout depends on it.
func assertTargetNamed(t *testing.T, target, reported string) {
	t.Helper()
	switch target {
	case DeviceMooer:
		if _, ok := mo.ModelByName(reported); !ok {
			t.Fatalf("result target = %q, want a Mooer model", reported)
		}
	case DeviceNUX:
		if _, ok := nx.ModelByName(reported); !ok {
			t.Fatalf("result target = %q, want a NUX Mighty unit", reported)
		}
	case DeviceNUXMK2:
		if _, ok := mk2.ModelByName(reported); !ok {
			t.Fatalf("result target = %q, want a NUX Mighty Amp unit", reported)
		}
	default:
		if reported != target {
			t.Fatalf("result target = %q, want %q", reported, target)
		}
	}
}

// targetModel is the --model a conversion to this target is given: a Mooer
// model for the Mooer target and a NUX unit for the NUX target, where the unit
// chooses the file extension.
func targetModel(target string) string {
	switch target {
	case DeviceNUX:
		return nx.Default().Name
	case DeviceNUXMK2:
		return mk2.Default().Name
	}
	return "ge200"
}

// assertTargetReads decodes a written preset with the decoder of the device it
// was written for, so a file that only looks right fails here.
func assertTargetReads(t *testing.T, target, path string) {
	t.Helper()
	if device := SourceDevice(path); device != target {
		t.Fatalf("%s declares device %q, want %q", path, device, target)
	}
	reader, ok := targetReaders[target]
	if !ok {
		t.Fatalf("no decoder registered for %s", target)
	}
	reader(t, path)
}

// targetReaders decodes a file with each device's own decoder.
var targetReaders = map[string]func(t *testing.T, path string){
	DeviceGigboard: assertRigReads,
	DeviceMooer:    assertMooerReads,
	DeviceGP200:    assertGP200Reads,
	DeviceTHR:      assertTHRReads,
	DeviceWaza:     assertWazaReads,
	DeviceNUX:      assertNUXReads,
	DeviceNUXMK2:   assertNUXMK2Reads,
}

func assertRigReads(t *testing.T, path string) {
	t.Helper()
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var file rig.RigFile
	if err := json.Unmarshal(written, &file); err != nil {
		t.Fatalf("parse rig %s: %v", path, err)
	}
	if _, err := rig.Describe(&file); err != nil {
		t.Fatalf("describe rig %s: %v", path, err)
	}
}

func assertMooerReads(t *testing.T, path string) {
	t.Helper()
	detection, err := mo.DetectMOFile(path)
	if err != nil {
		t.Fatalf("detect mooer preset %s: %v", path, err)
	}
	if _, err := mo.ReadMOFile(detection.Model, path); err != nil {
		t.Fatalf("read mooer preset %s: %v", path, err)
	}
}

func assertGP200Reads(t *testing.T, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if _, err := gp.Unmarshal(data); err != nil {
		t.Fatalf("parse gp200 preset %s: %v", path, err)
	}
}

func assertTHRReads(t *testing.T, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if _, err := thrdevice.UnmarshalThrl6p(data); err != nil {
		t.Fatalf("parse thr preset %s: %v", path, err)
	}
}

func assertWazaReads(t *testing.T, path string) {
	t.Helper()
	if _, err := wazadevice.ReadTSLFile(path); err != nil {
		t.Fatalf("read waza patch %s: %v", path, err)
	}
}

func assertNUXReads(t *testing.T, path string) {
	t.Helper()
	if _, err := nx.ReadFile(path); err != nil {
		t.Fatalf("read NUX patch %s: %v", path, err)
	}
}

// assertNUXMK2Reads reads a written Mighty Amp link back and checks the unit
// stamps it: the link names one of the family's units and its own format.
func assertNUXMK2Reads(t *testing.T, path string) {
	t.Helper()
	_, unit, err := mk2.ReadFile(path)
	if err != nil {
		t.Fatalf("read Mighty Amp link %s: %v", path, err)
	}
	if _, ok := mk2.ModelByName(unit.Name); !ok {
		t.Fatalf("%s names unit %q, want a Mighty Amp unit", path, unit.Name)
	}
}

// seedPresets writes one preset per source device: the Gigboard rig the other
// tests use, that same tone converted onto each other device, and a Cortex
// preset built directly, since the unit is a source only.
func seedPresets(t *testing.T, dir string) map[string]string {
	t.Helper()
	rigPath := rigFixture(t, dir)
	seeds := map[string]string{DeviceGigboard: rigPath}
	for _, device := range writableDevices() {
		if device == DeviceGigboard {
			continue
		}
		result, err := Convert(DeviceGigboard, device, rigPath, dir, targetModel(device), "")
		if err != nil {
			t.Fatalf("seed a %s preset: %v", device, err)
		}
		seeds[device] = result.Path
	}
	seeds[DeviceQC] = qcFixture(t, dir)
	return seeds
}

// qcFixture writes a Cortex preset of the same tone, unencrypted (the serial
// is what unlocks a preset that came off a unit).
func qcFixture(t *testing.T, dir string) string {
	t.Helper()
	d := qcdevice.Default()
	dump, err := qcdevice.BuildPreset(d.Catalog, qcdevice.DesignSpec{
		Name: "QC Seed",
		Blocks: []qcdevice.BlockSpec{
			{Model: d.Amps[0].Name},
			{Model: d.Cabs[0].Name},
		},
	})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}
	data, err := qcdevice.EncodePreset("", dump)
	if err != nil {
		t.Fatalf("EncodePreset: %v", err)
	}
	path := filepath.Join(dir, "QC Seed.pb")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}
