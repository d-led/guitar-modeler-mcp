package convert

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gp "github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	mo "github.com/d-led/guitar-modeler-mcp/internal/mooer"
	qcdevice "github.com/d-led/guitar-modeler-mcp/internal/qc"
	thrdevice "github.com/d-led/guitar-modeler-mcp/internal/thr"
	wazadevice "github.com/d-led/guitar-modeler-mcp/internal/waza"
)

func TestGigboardRigBecomesAGP200Preset(t *testing.T) {
	// given a Gigboard rig with a JCM800 amp, a cab and a Tube Screamer
	dir := t.TempDir()
	rigPath := rigFixture(t, dir)

	// when it is converted
	result, err := GigboardToGP200(rigPath, dir)
	if err != nil {
		t.Fatalf("GigboardToGP200: %v", err)
	}

	// then the file is a readable GP-200 preset with the mapped amp
	data, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("read %s: %v", result.Path, err)
	}
	preset, err := gp.Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	amp := gp.EffectName(preset.Blocks[3].EffectID)
	if !strings.Contains(amp, "800") {
		t.Fatalf("amp = %q, want a GP-200 JCM800", amp)
	}

	// and the report names both the mapping and every block that did not travel
	text := result.ReportText()
	for _, want := range []string{"Mapped gigboard -> gp200", "-> UK 800", "Green OD"} {
		if !strings.Contains(text, want) {
			t.Fatalf("report missing %q:\n%s", want, text)
		}
	}
	if result.Plan.Coverage != 1 {
		t.Fatalf("coverage = %g, want 1 for three mappable blocks", result.Plan.Coverage)
	}
}

func TestGP200PresetBecomesAGigboardRig(t *testing.T) {
	// given a GP-200 preset with a JCM800 amp
	dir := t.TempDir()
	preset, _, err := gp.BuildPreset(gp.Spec{Name: "Back Again", Amp: "UK 800"})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}
	data, err := preset.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	input := filepath.Join(dir, "Back Again.prst")
	if err := os.WriteFile(input, data, 0o600); err != nil {
		t.Fatalf("write input: %v", err)
	}

	// when it is converted
	result, err := GP200ToGigboard(input, dir)
	if err != nil {
		t.Fatalf("GP200ToGigboard: %v", err)
	}

	// then the written file is a rig whose amp is the Gigboard JCM800
	written, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("read %s: %v", result.Path, err)
	}
	var file rig.RigFile
	if err := json.Unmarshal(written, &file); err != nil {
		t.Fatalf("parse the written rig: %v", err)
	}
	summary, err := rig.Describe(&file)
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	amp := summaryModuleString(summary, "Amp", "Type")
	if !strings.Contains(amp, "800") {
		t.Fatalf("amp = %q, want the Gigboard JCM800", amp)
	}
	if !strings.Contains(result.ReportText(), "Mapped gp200 -> gigboard") {
		t.Fatalf("report = %q, want the mapping named", result.ReportText())
	}
}

func TestQuadCortexPresetBecomesAGigboardRig(t *testing.T) {
	// given a Cortex preset with a JCM800-style amp and a cab
	dir := t.TempDir()
	d := qcdevice.Default()
	dump, err := qcdevice.BuildPreset(d.Catalog, qcdevice.DesignSpec{
		Name: "QC Back",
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
	input := filepath.Join(dir, "QC Back.pb")
	if err := os.WriteFile(input, data, 0o600); err != nil {
		t.Fatalf("write input: %v", err)
	}

	// when it is converted
	result, err := QCToGigboard(input, dir, "")
	if err != nil {
		t.Fatalf("QCToGigboard: %v", err)
	}

	// then the written rig has a Gigboard amp and names the mapping
	written, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("read %s: %v", result.Path, err)
	}
	var file rig.RigFile
	if err := json.Unmarshal(written, &file); err != nil {
		t.Fatalf("parse the written rig: %v", err)
	}
	summary, err := rig.Describe(&file)
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if summaryModuleString(summary, "Amp", "Type") == "" {
		t.Fatal("the written rig has no amp")
	}
	if !strings.Contains(result.ReportText(), "Mapped quad-cortex -> gigboard") {
		t.Fatalf("report = %q, want the mapping named", result.ReportText())
	}
}

func TestGigboardRigBecomesAWazaPatch(t *testing.T) {
	// given a Gigboard rig
	dir := t.TempDir()

	// when it is converted to the Waza Air
	result, err := GigboardToWaza(rigFixture(t, dir), dir)
	if err != nil {
		t.Fatalf("GigboardToWaza: %v", err)
	}

	// then the file is a readable backup with an amp in its first patch
	backup, err := wazadevice.ReadTSLFile(result.Path)
	if err != nil {
		t.Fatalf("ReadTSLFile: %v", err)
	}
	patches := backup.Patches()
	if len(patches) != 1 || patches[0].ReadParams().AmpType == "" {
		t.Fatal("the Waza backup has no amp")
	}
	if !strings.Contains(result.ReportText(), "Mapped gigboard -> wazaair") {
		t.Fatalf("report = %q, want the mapping named", result.ReportText())
	}
}

func TestWazaPatchBecomesAGigboardRig(t *testing.T) {
	// given a Waza backup with one patch
	dir := t.TempDir()
	d := wazadevice.Default()
	tmpl, err := wazadevice.TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}
	patch := wazadevice.ApplySpec(tmpl, wazadevice.Spec{Name: "Waza Back", Amp: d.Amps[0].Name})
	backup := wazadevice.NewBackup("Waza Back")
	backup.SetPatches([]wazadevice.Patch{patch})
	input := filepath.Join(dir, "Waza Back.tsl")
	if err := wazadevice.WriteTSLFile(input, backup); err != nil {
		t.Fatalf("WriteTSLFile: %v", err)
	}

	// when it is converted
	result, err := WazaToGigboard(input, dir)
	if err != nil {
		t.Fatalf("WazaToGigboard: %v", err)
	}

	// then the written rig has a Gigboard amp and names the mapping
	written, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("read %s: %v", result.Path, err)
	}
	var file rig.RigFile
	if err := json.Unmarshal(written, &file); err != nil {
		t.Fatalf("parse the written rig: %v", err)
	}
	summary, err := rig.Describe(&file)
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if summaryModuleString(summary, "Amp", "Type") == "" {
		t.Fatal("the written rig has no amp")
	}
	if !strings.Contains(result.ReportText(), "Mapped wazaair -> gigboard") {
		t.Fatalf("report = %q, want the mapping named", result.ReportText())
	}
}

func TestGigboardRigBecomesATHRSound(t *testing.T) {
	// given a Gigboard rig
	dir := t.TempDir()

	// when it is converted to the THR
	result, err := GigboardToTHR(rigFixture(t, dir), dir)
	if err != nil {
		t.Fatalf("GigboardToTHR: %v", err)
	}

	// then the file is a readable THR preset with an amp selected
	data, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("read %s: %v", result.Path, err)
	}
	spec, err := thrdevice.UnmarshalThrl6p(data)
	if err != nil {
		t.Fatalf("UnmarshalThrl6p: %v", err)
	}
	if spec.Amp == "" {
		t.Fatal("the THR preset has no amp")
	}
	if !strings.Contains(result.ReportText(), "Mapped gigboard -> thr") {
		t.Fatalf("report = %q, want the mapping named", result.ReportText())
	}
}

func TestTHRPresetBecomesAGigboardRig(t *testing.T) {
	// given a THR preset with its default amp and cab
	dir := t.TempDir()
	d := thrdevice.Default()
	spec := thrdevice.NewSpec()
	spec.Name = "THR Back"
	spec.Amp = d.Amps[0].Name
	spec.Cab = d.Cabs[0].Name
	input := filepath.Join(dir, "THR Back.thrl6p")
	if err := os.WriteFile(input, thrdevice.MarshalThrl6p(spec), 0o600); err != nil {
		t.Fatalf("write input: %v", err)
	}

	// when it is converted
	result, err := THRToGigboard(input, dir)
	if err != nil {
		t.Fatalf("THRToGigboard: %v", err)
	}

	// then the written rig has a Gigboard amp and names the mapping
	written, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("read %s: %v", result.Path, err)
	}
	var file rig.RigFile
	if err := json.Unmarshal(written, &file); err != nil {
		t.Fatalf("parse the written rig: %v", err)
	}
	summary, err := rig.Describe(&file)
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if summaryModuleString(summary, "Amp", "Type") == "" {
		t.Fatal("the written rig has no amp")
	}
	if !strings.Contains(result.ReportText(), "Mapped thr -> gigboard") {
		t.Fatalf("report = %q, want the mapping named", result.ReportText())
	}
}

func summaryModuleString(s rig.Summary, module, key string) string {
	for _, m := range s.Modules {
		if m.Name == module {
			value, _ := m.Params[key].(string)
			return value
		}
	}
	return ""
}

func rigFixture(t *testing.T, dir string) string {
	t.Helper()
	builder, err := rig.NewBuilder(catalog.New())
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	file, err := builder.Build(rig.Spec{
		Name: "Converted",
		Blocks: []rig.Block{
			{Type: "Amp", Enabled: true, Params: map[string]any{"Type": "82 Lead 800 100W"}},
			{Type: "Cab", Enabled: true, Params: map[string]any{"CabType": "4x12 Green 25W"}},
			{Type: "Green JRC-OD", Enabled: true, Params: map[string]any{"Drive": 40.0}},
		},
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	path, err := file.Write(dir)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	return path
}

// The THR calls a compressor's amount knob Sustain; the shared knob vocabulary
// calls it gain. It must land on the THR's own knob, or the preset plays at
// noon.
func TestTheTHRTakesTheCompressorsSustain(t *testing.T) {
	// given a rig with a compressor set to 35
	dir := t.TempDir()
	builder, err := rig.NewBuilder(catalog.New())
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	file, err := builder.Build(rig.Spec{
		Name: "Sustained",
		Blocks: []rig.Block{
			{Type: "Gray Comp", Enabled: true, Params: map[string]any{"Sustain": 35.0, "Level": 75.0}},
			{Type: "Amp", Enabled: true, Params: map[string]any{"Type": "82 Lead 800 100W"}},
			{Type: "Cab", Enabled: true, Params: map[string]any{"CabType": "4x12 Green 25W"}},
		},
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	path, err := file.Write(dir)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}

	// when the tone is written for the THR
	result, err := Convert(DeviceGigboard, DeviceTHR, path, dir, "", "")
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}

	// then the compressor's sustain is the one the rig asked for
	data, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("read %s: %v", result.Path, err)
	}
	spec, err := thrdevice.UnmarshalThrl6p(data)
	if err != nil {
		t.Fatalf("UnmarshalThrl6p: %v", err)
	}
	if !spec.Compressor || spec.CompParams.Sustain != 35 {
		t.Fatalf("compressor %v sustain %d, want it on at 35", spec.Compressor, spec.CompParams.Sustain)
	}
}

func TestGigboardToneBecomesAMooerPresetWithItsKnobs(t *testing.T) { // given a Gigboard rig whose amp gain sits at 60
	dir := t.TempDir()
	path := writeGainRig(t, dir, 60)

	// when it is converted to the GE200
	result, err := GigboardToMooer(path, dir, "ge200")
	if err != nil {
		t.Fatalf("GigboardToMooer: %v", err)
	}

	// then the preset the device reads back carries that gain
	detection, err := mo.DetectMOFile(result.Path)
	if err != nil {
		t.Fatalf("DetectMOFile: %v", err)
	}
	preset, err := mo.ReadMOFile(detection.Model, result.Path)
	if err != nil {
		t.Fatalf("ReadMOFile: %v", err)
	}
	if preset.Amp.Gain != 60 {
		t.Fatalf("amp gain = %d, want 60; copied notes: %v", preset.Amp.Gain, result.Verbatim)
	}
}

// writeGainRig writes a one-amp rig at a given gain.
func writeGainRig(t *testing.T, dir string, gain float64) string {
	t.Helper()
	builder, err := rig.NewBuilder(catalog.New())
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	file, err := builder.Build(rig.Spec{
		Name: "Gain Tone",
		Blocks: []rig.Block{
			{Type: "Amp", Enabled: true, Params: map[string]any{"Type": "82 Lead 800 100W", "GainA": gain}},
			{Type: "Cab", Enabled: true, Params: map[string]any{"CabType": "4x12 Green 25W"}},
		},
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	path, err := file.Write(dir)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	return path
}

func TestAMooerPresetKeepsTheGainOnTheWayBack(t *testing.T) {
	// given a GE200 preset made from a Gigboard tone at gain 60
	dir := t.TempDir()
	source := writeGainRig(t, dir, 60)
	preset, err := GigboardToMooer(source, dir, "ge200")
	if err != nil {
		t.Fatalf("GigboardToMooer: %v", err)
	}

	// when it is mapped back to a rig
	back, err := MooerToGigboard(preset.Path, dir)
	if err != nil {
		t.Fatalf("MooerToGigboard: %v", err)
	}

	// then the amp gain is still 60
	file, err := readRigFile(back.Path)
	if err != nil {
		t.Fatalf("readRigFile: %v", err)
	}
	summary, err := rig.Describe(file)
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	for _, slot := range summary.Slots {
		for _, m := range summary.Modules {
			if m.Name != slot || !strings.HasPrefix(slot, "Amp") {
				continue
			}
			if got := m.Params["GainA"]; got != 60.0 {
				t.Fatalf("%s GainA = %v, want 60", slot, got)
			}
			return
		}
	}
	t.Fatalf("no amp block in the mapped rig: %v", summary.Slots)
}

func TestAPresetMovesBetweenTwoDevicesThatSkipTheGigboard(t *testing.T) {
	// given a GE200 preset made from a Gigboard tone at gain 60
	dir := t.TempDir()
	source := writeGainRig(t, dir, 60)
	preset, err := GigboardToMooer(source, dir, "ge200")
	if err != nil {
		t.Fatalf("GigboardToMooer: %v", err)
	}

	// when it goes straight to the THR
	result, err := Convert(DeviceMooer, DeviceTHR, preset.Path, dir, "", "")
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}

	// then the THR file carries the amp and its gain
	data, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("read %s: %v", result.Path, err)
	}
	spec, err := thrdevice.UnmarshalThrl6p(data)
	if err != nil {
		t.Fatalf("UnmarshalThrl6p: %v", err)
	}
	if result.Target != DeviceTHR || spec.Amp == "" || spec.AmpParams.Gain != 60 {
		t.Fatalf("target %q, amp %q gain %d; want the THR with gain 60", result.Target, spec.Amp, spec.AmpParams.Gain)
	}
}

func TestTheQuadCortexIsASourceOnly(t *testing.T) {
	// given a Gigboard tone
	dir := t.TempDir()
	source := writeGainRig(t, dir, 60)

	// then writing a Cortex preset is refused for the reason there is no file
	if _, err := Convert(DeviceGigboard, DeviceQC, source, dir, "", ""); err == nil {
		t.Fatal("expected the Cortex to refuse being a target")
	} else if !strings.Contains(err.Error(), "Cortex Cloud") {
		t.Fatalf("error %q does not name the sync route", err)
	}
}

// TestALegacyTHRIsASourceOnly: the THR10 keeps no preset file of the kind this
// tool writes, and planning its draft as a THR-II failed with "no amp block could
// be placed on the THR", which says nothing about the reason.
func TestALegacyTHRIsASourceOnly(t *testing.T) {
	// given a Gigboard tone
	dir := t.TempDir()
	source := writeGainRig(t, dir, 60)

	// then writing it for the legacy THR10 is refused, naming the device
	_, err := Convert(DeviceGigboard, DeviceTHR, source, dir, "thr10", "")
	if err == nil {
		t.Fatal("expected the legacy THR10 to refuse being a target")
	}
	if !strings.Contains(err.Error(), "Yamaha THR10") {
		t.Fatalf("error %q does not name the device", err)
	}
}

func TestAnUnknownSourceIsRefused(t *testing.T) {
	// given a file of a device this build has no decoder for
	dir := t.TempDir()
	source := writeGainRig(t, dir, 60)

	// then the conversion says which devices it can read
	if _, err := Convert("boss-katana", DeviceTHR, source, dir, "", ""); err == nil {
		t.Fatal("expected an unknown source to be refused")
	}
}

func TestAPresetFileDeclaresItsDevice(t *testing.T) {
	// given one file per supported source
	cases := map[string]string{
		"tone.rig":    DeviceGigboard,
		"tone.mo":     DeviceMooer,
		"tone.prst":   DeviceGP200,
		"tone.thrl6p": DeviceTHR,
		"tone.tsl":    DeviceWaza,
		"tone.pb":     DeviceQC,
	}

	// then each extension declares its own device, case-insensitively
	for path, want := range cases {
		if got := SourceDevice(path); got != want {
			t.Errorf("SourceDevice(%q) = %q, want %q", path, got, want)
		}
		if got := SourceDevice(strings.ToUpper(path)); got != want {
			t.Errorf("SourceDevice(%q) = %q, want %q", strings.ToUpper(path), got, want)
		}
	}
}

func TestAnUndeclaredExtensionIsReadAsARigAndSaysSo(t *testing.T) {
	// given a file whose extension names no device
	// then it is read as the format this tool designs...
	if got := SourceDevice("score.txt"); got != DeviceGigboard {
		t.Fatalf("SourceDevice(score.txt) = %q, want %q", got, DeviceGigboard)
	}
	// ...and no device is claimed for it
	if device, known := DeclaredSource("score.txt"); known {
		t.Fatalf("DeclaredSource(score.txt) = %q, want no declaration", device)
	}
}

func TestAnUnnamedTargetIsTheOtherDevice(t *testing.T) {
	// given no target
	// then a rig goes to a Mooer preset and anything else back to a rig
	if got := DefaultTarget(DeviceGigboard); got != DeviceMooer {
		t.Fatalf("DefaultTarget(gigboard) = %q, want %q", got, DeviceMooer)
	}
	for _, source := range []string{DeviceMooer, DeviceGP200, DeviceTHR, DeviceWaza, DeviceQC} {
		if got := DefaultTarget(source); got != DeviceGigboard {
			t.Errorf("DefaultTarget(%s) = %q, want %q", source, got, DeviceGigboard)
		}
	}
}
