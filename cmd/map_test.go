package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestMapRefusesALegacyTHRAsATarget: the THR10 takes no preset file of the kind
// this tool writes, and mapping a tone onto it used to write a THR-II file under
// the THR10's name.
func TestMapRefusesALegacyTHRAsATarget(t *testing.T) {
	dir := t.TempDir()
	source := gp200Preset(t, dir)

	err := runCLI("map", source, "--to", "thr10", "--out", filepath.Join(dir, "out"))
	if err == nil {
		t.Fatal("expected the legacy THR10 to refuse being a target")
	}
	if !strings.Contains(err.Error(), "Yamaha THR10") {
		t.Fatalf("error %q does not name the device", err)
	}
}

// TestMapWithoutAModelWritesTheDefaultMooerLayout: the model flag means the Mooer
// layout, and leaving it out still writes the default one instead of nothing.
func TestMapWithoutAModelWritesTheDefaultMooerLayout(t *testing.T) {
	dir := t.TempDir()
	source := gp200Preset(t, dir)
	out := filepath.Join(dir, "out")

	if err := runCLI("map", source, "--to", "mooer", "--out", out); err != nil {
		t.Fatalf("map to mooer: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "Tone.mo")); err != nil {
		t.Fatalf("no Mooer preset in %s: %v", out, err)
	}
}

// gp200Preset writes a preset for the GP-200 and returns its path.
func gp200Preset(t *testing.T, dir string) string {
	t.Helper()
	out, err := runCLIOutput("configure", "--device", "gp200", "--gain", "crunch",
		"--name", "Tone", "--room", "hall", "--echo", "wash", "--out", dir)
	if err != nil {
		t.Fatalf("configure: %v", err)
	}
	report := decodeSketchReport(t, out)
	if report.DeviceFile == "" {
		t.Fatal("the draft wrote no GP-200 preset to map")
	}
	return report.DeviceFile
}

// TestMapRefusesTheDeviceTheFileAlreadyBelongsTo: the target can be named the way
// the tool prints it, and a display name is the same device as its id, so naming
// that device is the mistake the id refuses.
func TestMapRefusesTheDeviceTheFileAlreadyBelongsTo(t *testing.T) {
	dir := t.TempDir()
	source := gp200Preset(t, dir)

	err := runCLI("map", source, "--to", "Valeton GP-200", "--out", filepath.Join(dir, "out"))
	if err == nil {
		t.Fatal("expected a map onto the preset's own device to be refused")
	}
	if !strings.Contains(err.Error(), "both") {
		t.Fatalf("error %q does not say the two are the same device", err)
	}
}

// TestMapMovesAPresetBetweenTwoModelsOfOneFamily: the four Mooer models differ in
// their lists - and the classic GE150 writes JSON where the others write the
// binary record - so a preset made on one is a preset a person can want on another.
// Naming the model is what says which.
func TestMapMovesAPresetBetweenTwoModelsOfOneFamily(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "out")

	if err := runCLI("map", "../internal/mooer/testdata/ge200-lead.mo", "--to", "mooer",
		"--model", "ge150pro", "--out", out); err != nil {
		t.Fatalf("map a GE200 preset onto the GE150 Pro: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "LEAD LIVEPLAYRO.mo")); err != nil {
		t.Fatalf("no GE150 Pro preset in %s: %v", out, err)
	}
}

// TestMapRefusesOneFamilyWithoutAModel: without a model there is nothing to move
// to, so the refusal names the flag rather than writing a copy.
func TestMapRefusesOneFamilyWithoutAModel(t *testing.T) {
	dir := t.TempDir()

	err := runCLI("map", "../internal/mooer/testdata/ge200-lead.mo", "--to", "mooer",
		"--out", filepath.Join(dir, "out"))
	if err == nil {
		t.Fatal("a map onto the same family without a model should be refused")
	}
	if !strings.Contains(err.Error(), "--model") {
		t.Fatalf("error %q does not name the flag that says where it goes", err)
	}
}

// TestMapDoesNotReplaceTheFileItReads: a conversion between two models of one
// family writes the source's own extension, so a preset named after its file would
// be re-encoded over the preset it read. The file is left exactly as it was, and
// the refusal says where to write instead.
func TestMapDoesNotReplaceTheFileItReads(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "LEAD LIVEPLAYRO.mo")
	data, err := os.ReadFile("../internal/mooer/testdata/ge200-lead.mo")
	if err != nil {
		t.Fatalf("read the fixture: %v", err)
	}
	if err := os.WriteFile(source, data, 0o600); err != nil {
		t.Fatalf("copy the fixture: %v", err)
	}

	err = runCLI("map", source, "--to", "mooer", "--model", "ge200", "--out", dir)
	if err == nil {
		t.Fatal("a map onto the file it read should be refused")
	}
	if !strings.Contains(err.Error(), "--out") {
		t.Fatalf("error %q does not say where to write instead", err)
	}
	after, err := os.ReadFile(source)
	if err != nil {
		t.Fatalf("read the source again: %v", err)
	}
	if string(after) != string(data) {
		t.Fatal("the preset that was read is not the preset that is there now")
	}
}
