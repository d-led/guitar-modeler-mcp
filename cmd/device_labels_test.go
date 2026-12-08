package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTheDeviceMenuUsesTheProperNames: a person picks "Yamaha THR-II", not the
// id the file encoder happens to use.
func TestTheDeviceMenuUsesTheProperNames(t *testing.T) {
	labels := deviceLabels(configurableDevices())

	for _, want := range []string{"HeadRush Gigboard", "Yamaha THR-II", "Valeton GP-200"} {
		if !containsLabel(labels, want) {
			t.Errorf("the menu does not offer %q: %v", want, labels)
		}
	}
	if containsLabel(labels, "thr") {
		t.Errorf("the menu offers the id \"thr\" as well: %v", labels)
	}
}

// TestAPickedNameBecomesTheIDTheWriterTakes: the menu label is for reading and the
// id is for writing, and the two must meet.
func TestAPickedNameBecomesTheIDTheWriterTakes(t *testing.T) {
	if id := deviceID("Yamaha THR-II"); id != "thr" {
		t.Errorf("Yamaha THR-II maps to %q, want thr", id)
	}
	if id := deviceID("thr"); id != "thr" {
		t.Errorf("an id given as a flag should pass through, got %q", id)
	}
}

// TestTheMooerModelsAreNamedProperly: the four Mooer models share an extension, so
// the question is which unit plays the preset, in its own name.
func TestTheMooerModelsAreNamedProperly(t *testing.T) {
	labels, _ := mooerModelChoices()
	if !containsLabel(labels, "Mooer GE150 Pro Li / GE150 Max") {
		t.Fatalf("the models are offered as %v", labels)
	}
	if id := mooerModelID("Mooer GE200"); id != "ge200" {
		t.Errorf("Mooer GE200 maps to %q, want ge200", id)
	}
}

// TestTheReportNamesTheDeviceProperly: the JSON a caller reads says which unit the
// preset is for, in that unit's name.
func TestTheReportNamesTheDeviceProperly(t *testing.T) {
	dir := t.TempDir()
	copyFixture(t, fixturePath("tone-440.mp3"), dir)
	t.Chdir(dir)

	out, err := runCLIOutput("sketch", "tone-440.mp3", "--device", "thr", "--out", dir)
	if err != nil {
		t.Fatalf("sketch: %v", err)
	}
	report := decodeSketchReport(t, out)
	if report.Device != "Yamaha THR-II" {
		t.Errorf("the report names the device %q, want its proper name", report.Device)
	}
}

// copyFixture puts a test fixture into a working directory.
func copyFixture(t *testing.T, fixture, dir string) {
	t.Helper()
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatalf("read the fixture: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, filepath.Base(fixture)), data, 0o600); err != nil {
		t.Fatalf("write the fixture: %v", err)
	}
}

// fixturePath is a recording kept beside the audio package's tests.
func fixturePath(name string) string {
	return filepath.Join("..", "internal", "audio", "testdata", name)
}

// containsLabel reports whether a menu offers this label.
func containsLabel(labels []string, want string) bool {
	for _, label := range labels {
		if strings.EqualFold(label, want) {
			return true
		}
	}
	return false
}
