package cmd

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/configure"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// `configure` is the entrance for a player who has no recording: they name a
// gain character, a space and an echo, and the numbers a device wants come out
// of those words.
func TestConfigureTurnsWordsIntoADevicePreset(t *testing.T) {
	dir := t.TempDir()

	out, err := runCLIOutput("configure", "--device", "gigboard", "--gain", "crunch",
		"--room", "hall", "--echo", "in tempo", "--division", "dotted eighth",
		"--bpm", "96", "--out", dir)
	if err != nil {
		t.Fatalf("configure: %v", err)
	}
	report := decodeSketchReport(t, out)
	draft, err := xchange.ReadFile(report.Intermediate)
	if err != nil {
		t.Fatalf("read the draft: %v", err)
	}

	if draft.Name != "Crunch hall" {
		t.Errorf("the draft should be named after the words chosen, got %q", draft.Name)
	}
	delay := blockNamed(t, draft, "Delay")
	if got := delay.Params[0]; got.Canonical != "time" || got.Value != 469 {
		t.Errorf("a dotted eighth at 96 bpm is 469 ms, got %+v", got)
	}
	if !strings.Contains(delay.Hint.Reason, "96 bpm") {
		t.Errorf("the hint should say where the milliseconds came from, got %q", delay.Hint.Reason)
	}
	if draft.TempoBPM != 96 {
		t.Errorf("the draft should keep the tempo the echo was measured against, got %g", draft.TempoBPM)
	}
}

// TestConfigureWritesTheDeviceFileToo: the words reach the device's own preset,
// not only the neutral draft.
func TestConfigureWritesTheDeviceFileToo(t *testing.T) {
	dir := t.TempDir()

	out, err := runCLIOutput("configure", "--device", "gigboard", "--gain", "clean",
		"--room", "no room", "--out", dir, "--name", "Dry Clean")
	if err != nil {
		t.Fatalf("configure: %v", err)
	}
	report := decodeSketchReport(t, out)
	if report.DeviceFile == "" {
		t.Fatal("a gigboard takes a preset file, and none was written")
	}

	file, err := readRigFile(report.DeviceFile)
	if err != nil {
		t.Fatalf("read the written rig: %v", err)
	}
	summary, err := rig.Describe(file)
	if err != nil {
		t.Fatalf("describe the written rig: %v", err)
	}
	if !moduleNamed(summary, "Amp") {
		t.Errorf("modules = %+v, want the chosen amp on the device", summary.Modules)
	}
	if moduleNamed(summary, "AIR Reverb") {
		t.Error("no room was chosen, so no reverb should be in the chain")
	}
}

// TestConfigureSaysHowToGetTheQuestionsWhenGumIsMissing: a person who ran the
// command expecting menus should learn what to install, not only which flag is
// empty.
func TestConfigureSaysHowToGetTheQuestionsWhenGumIsMissing(t *testing.T) {
	if configure.Available() {
		t.Skip("gum is installed here, so the questions would have been asked")
	}

	_, err := runCLIOutput("configure", "--device", "gigboard")
	if err == nil {
		t.Fatal("no gain character was given, so configure cannot finish")
	}
	if !strings.Contains(err.Error(), "gum") {
		t.Errorf("the error should say how to get the menus, got %q", err)
	}
}

// TestConfigureUsesTheModelsAPersonNames: a catalog that does not tag its amps by
// gain character returns its first model every time, so the way out is to name
// the one you mean.
func TestConfigureUsesTheModelsAPersonNames(t *testing.T) {
	dir := t.TempDir()

	out, err := runCLIOutput("configure", "--device", "gp200", "--gain", "highgain",
		"--amp", "Mess4 LD", "--cab", "Bad-KT", "--out", dir)
	if err != nil {
		t.Fatalf("configure with named models: %v", err)
	}
	report := decodeSketchReport(t, out)

	preset := readPreset(t, report.DeviceFile)
	if amp := blockOfRoleIn(t, preset, "amp"); amp.Model != "Mess4 LD" {
		t.Errorf("amp = %q, want the model that was named", amp.Model)
	}
	if cab := blockOfRoleIn(t, preset, "cab"); cab.Model != "Bad-KT" {
		t.Errorf("cab = %q, want the cabinet that was named", cab.Model)
	}
	if strings.Contains(strings.Join(report.Notes, " "), "stands in") || strings.Contains(strings.Join(report.Notes, " "), "catalog's first") {
		t.Errorf("nothing stood in, a person chose: %v", report.Notes)
	}
}

// TestConfigureRefusesAModelTheDeviceDoesNotHave: a typo is one clear error.
func TestConfigureRefusesAModelTheDeviceDoesNotHave(t *testing.T) {
	dir := t.TempDir()

	_, err := runCLIOutput("configure", "--device", "gp200", "--gain", "highgain",
		"--amp", "Not An Amp", "--out", dir)
	if err == nil {
		t.Fatal("the GP-200 has no such amp")
	}
	if !strings.Contains(err.Error(), "Not An Amp") {
		t.Errorf("the error should name the model, got %q", err)
	}
}

// TestConfigureNamesAValueTheDeviceCannotTake: the THR's reverb decay is a knob
// position, not a measured tail, so the 1.6 s a plate costs is named rather
// than left to look as if it were stored.
func TestConfigureNamesAValueTheDeviceCannotTake(t *testing.T) {
	dir := t.TempDir()

	out, err := runCLIOutput("configure", "--device", "thr", "--gain", "clean",
		"--room", "plate", "--out", dir)
	if err != nil {
		t.Fatalf("configure for the THR: %v", err)
	}

	if !strings.Contains(out, "decay = 1.6 s stays where the device has it") {
		t.Fatalf("the report should name the tail the THR cannot take:\n%s", out)
	}
}

// blockNamed finds the block whose model contains name, so a test can read the
// parameters it was given.
func blockNamed(t *testing.T, draft xchange.Preset, name string) xchange.Block {
	t.Helper()
	for _, block := range draft.Blocks() {
		if strings.Contains(block.Model, name) {
			return block
		}
	}
	t.Fatalf("the draft has no %s block: %+v", name, draft.Blocks())
	return xchange.Block{}
}

// blockOfRoleIn returns the block of a role from a neutral preset.
func blockOfRoleIn(t *testing.T, preset xchange.Preset, role string) xchange.Block {
	t.Helper()
	for _, block := range preset.Blocks() {
		if string(block.Role) == role {
			return block
		}
	}
	t.Fatalf("the preset has no %s block: %+v", role, preset.Blocks())
	return xchange.Block{}
}
