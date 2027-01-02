// Package convert runs the neutral-preset pipeline end to end for a device
// pair that has a decoder and an encoder, so the CLI and the MCP tool share one
// code path: decode the source, plan it onto the target, encode and write.
package convert

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
	gp "github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	mo "github.com/d-led/guitar-modeler-mcp/internal/mooer"
	nx "github.com/d-led/guitar-modeler-mcp/internal/nux"
	mk2 "github.com/d-led/guitar-modeler-mcp/internal/nuxmk2"
	qcdevice "github.com/d-led/guitar-modeler-mcp/internal/qc"
	thrdevice "github.com/d-led/guitar-modeler-mcp/internal/thr"
	wazadevice "github.com/d-led/guitar-modeler-mcp/internal/waza"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/gigboard"
	xgp200 "github.com/d-led/guitar-modeler-mcp/internal/xchange/gp200"
	xmooer "github.com/d-led/guitar-modeler-mcp/internal/xchange/mooer"
	xnux "github.com/d-led/guitar-modeler-mcp/internal/xchange/nux"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/plan"
	xqc "github.com/d-led/guitar-modeler-mcp/internal/xchange/qc"
	xthr "github.com/d-led/guitar-modeler-mcp/internal/xchange/thr"
	xwaza "github.com/d-led/guitar-modeler-mcp/internal/xchange/waza"
)

// Result is one finished conversion: where the file went, the plan, and what
// the target could not take.
type Result struct {
	Path     string
	Source   string
	Target   string
	Plan     plan.Report
	Lost     []string
	Verbatim []string
}

// The devices a conversion accepts. They are the ids device_list reports.
const (
	DeviceGigboard = gigboard.Device
	// DeviceMooer names the Mooer target; the model itself is chosen by name.
	DeviceMooer = "mooer"
	DeviceGP200 = xgp200.Device
	DeviceTHR   = xthr.Device
	DeviceWaza  = xwaza.Device
	// DeviceNUX names the NUX Mighty family; the unit itself is chosen by name
	// (the Mighty Plug Pro and the Mighty Space share one preset payload).
	DeviceNUX = xnux.Device
	// DeviceNUXMK2 names the Mighty Amp family (the Lite MKII and the 8BT
	// MKII): one 113-byte payload, exchanged as a nux://MightyAmp: QR link.
	DeviceNUXMK2 = "nux-mk2"
	// DeviceQC is a source only: the unit takes presets through Cortex Cloud,
	// not a file.
	DeviceQC = "quad-cortex"
	// DeviceIR is a source only: a preset in the neutral form, as the sketch
	// command writes it. It goes to any target the tool can write.
	DeviceIR = "ir"
)

// Convert maps the preset in input onto the target device: decode it into the
// neutral form, plan it there, then write the target's own file. Every pair
// uses this one path, so a conversion between two devices the Gigboard is not
// part of is the same code as one that goes through it.
func Convert(source, target, input, outDir, model, serial string) (Result, error) {
	if err := checkTargetTakesFile(target, model); err != nil {
		return Result{}, err
	}
	neutral, err := decodeSource(source, input, serial)
	if err != nil {
		return Result{}, err
	}
	// What was read, kept so a write that lands on the file being read can be
	// undone: a conversion between two models of one family writes the source's own
	// extension, so a preset named after its file would be re-encoded over it.
	original, err := os.ReadFile(input) // #nosec G304 -- the caller names the preset to convert
	if err != nil {
		return Result{}, err
	}
	result, err := encodeTarget(target, neutral, outDir, model)
	if err != nil {
		return Result{}, err
	}
	if same, err := sameFile(input, result.Path); err == nil && same {
		if err := fileutil.WriteFile(result.Path, original); err != nil {
			return Result{}, fmt.Errorf("%s is the file being read and could not be restored: %w", result.Path, err)
		}
		return Result{}, fmt.Errorf("%s is the file being read: write it somewhere else with --out", result.Path)
	}
	return result, nil
}

// sameFile reports whether two paths name the same file, whether one is a symlink
// to the other or the two are spelled differently.
func sameFile(a, b string) (bool, error) {
	first, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	second, err := os.Stat(b)
	if err != nil {
		return false, err
	}
	return os.SameFile(first, second), nil
}

// checkTargetTakesFile refuses a target that writes no preset file of this
// tool's kind, naming the device the way a person does. A legacy THR10 planned
// as a THR-II otherwise failed with "no amp block could be placed on the THR",
// which says nothing about the device never taking the file.
func checkTargetTakesFile(target, model string) error {
	if strings.EqualFold(target, DeviceQC) {
		return fmt.Errorf("the Quad Cortex takes presets through Cortex Cloud, not a file, so it is a source only")
	}
	if devices.TakesPresetFile(target, model) {
		return nil
	}
	named := target
	if strings.TrimSpace(model) != "" {
		named = model
	}
	return fmt.Errorf("%s takes no preset file of the kind this tool writes, so it is a source only",
		devices.Describe(named))
}

// SourceDevice names the device a preset file belongs to, from its extension.
// An extension that names no device is read as a Gigboard rig, the format the
// tool designs.
func SourceDevice(path string) string {
	if device, ok := DeclaredSource(path); ok {
		return device
	}
	return DeviceGigboard
}

// DeclaredSource names the device a preset file's extension declares, and
// whether the extension declares one at all.
func DeclaredSource(path string) (string, bool) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mo":
		return DeviceMooer, true
	case ".prst":
		return DeviceGP200, true
	case ".thrl6p":
		return DeviceTHR, true
	case ".tsl":
		return DeviceWaza, true
	case ".pb":
		return DeviceQC, true
	case ".mppropatch", ".mspatch", ".syx":
		return DeviceNUX, true
	case ".nuxqr":
		return DeviceNUXMK2, true
	case ".json":
		return DeviceIR, true
	}
	return "", false
}

// DefaultTarget is the device a preset goes to when the caller names none: the
// Gigboard for anything else, and a Mooer preset for a Gigboard rig.
func DefaultTarget(source string) string {
	if source == DeviceGigboard {
		return DeviceMooer
	}
	return DeviceGigboard
}

// Sources lists the identifiers Read accepts: every device a preset can be read
// off, and the neutral form itself.
func Sources() []string {
	return []string{DeviceGigboard, DeviceMooer, DeviceGP200, DeviceTHR, DeviceWaza, DeviceNUX, DeviceNUXMK2, DeviceQC, DeviceIR}
}

// Read decodes any preset file this tool can read into the neutral form,
// without writing anything. source may be left to SourceDevice, which reads it
// off the extension.
func Read(source, path, serial string) (xchange.Preset, error) {
	return decodeSource(source, path, serial)
}

// readers reads one device's preset file into the neutral form. Every device
// this tool reads is a row here and nowhere else.
var readers = map[string]func(input, serial string) (xchange.Preset, error){
	DeviceGigboard: func(input, _ string) (xchange.Preset, error) { return readGigboard(input) },
	DeviceMooer:    func(input, _ string) (xchange.Preset, error) { return readMooer(input) },
	DeviceGP200:    func(input, _ string) (xchange.Preset, error) { return readGP200(input) },
	DeviceTHR:      func(input, _ string) (xchange.Preset, error) { return readTHR(input) },
	DeviceWaza:     func(input, _ string) (xchange.Preset, error) { return readWaza(input) },
	DeviceNUX:      func(input, _ string) (xchange.Preset, error) { return readNUX(input) },
	DeviceNUXMK2:   func(input, _ string) (xchange.Preset, error) { return readNUXMK2(input) },
	DeviceQC:       readQC,
	DeviceIR:       func(input, _ string) (xchange.Preset, error) { return xchange.ReadFile(input) },
}

// decodeSource reads the source file into the neutral form. The source is a
// device the caller named, so it may be the display name the tool prints.
func decodeSource(source, input, serial string) (xchange.Preset, error) {
	read, ok := readers[devices.ID(source)]
	if !ok {
		return xchange.Preset{}, fmt.Errorf("cannot read a %q preset; the sources are %s",
			source, strings.Join(Sources(), ", "))
	}
	return read(input, serial)
}

// encodeTarget plans the neutral preset onto the target and writes its file.
func encodeTarget(target string, neutral xchange.Preset, outDir, model string) (Result, error) {
	switch devices.ID(target) {
	case DeviceGigboard:
		return toGigboard(neutral, outDir)
	case DeviceMooer:
		return toMooer(neutral, outDir, model)
	case DeviceGP200:
		return toGP200(neutral, outDir)
	case DeviceTHR:
		return toTHR(neutral, outDir)
	case DeviceWaza:
		return toWaza(neutral, outDir)
	case DeviceNUX:
		return toNUX(neutral, outDir, model)
	case DeviceNUXMK2:
		return toNUXMK2(neutral, outDir, model)
	case DeviceQC:
		return Result{}, fmt.Errorf("the Quad Cortex takes presets through Cortex Cloud, not a file, so it is a source only")
	default:
		return Result{}, fmt.Errorf("cannot write a %q preset; the targets are %s, %s, %s, %s, %s and %s",
			target, DeviceGigboard, DeviceMooer, DeviceGP200, DeviceTHR, DeviceWaza, DeviceNUX)
	}
}

// GigboardToGP200 reads a .rig, plans it for the Valeton GP-200 and writes the
// target .prst, returning the plan and what did not travel.
func GigboardToGP200(input, outDir string) (Result, error) {
	return Convert(DeviceGigboard, DeviceGP200, input, outDir, "", "")
}

// GP200ToGigboard reads a .prst, plans it for the HeadRush Gigboard and writes
// the target .rig, returning the plan and what did not travel.
func GP200ToGigboard(input, outDir string) (Result, error) {
	return Convert(DeviceGP200, DeviceGigboard, input, outDir, "", "")
}

// GigboardToTHR reads a .rig, plans it for the Yamaha THR-II and writes the
// target .thrl6p, returning the plan and what did not travel.
func GigboardToTHR(input, outDir string) (Result, error) {
	return Convert(DeviceGigboard, DeviceTHR, input, outDir, "", "")
}

// THRToGigboard reads a .thrl6p, plans it for the HeadRush Gigboard and writes
// the target .rig, returning the plan and what did not travel.
func THRToGigboard(input, outDir string) (Result, error) {
	return Convert(DeviceTHR, DeviceGigboard, input, outDir, "", "")
}

// GigboardToWaza reads a .rig, plans it for the BOSS Waza Air and writes the
// target .tsl, returning the plan and what did not travel.
func GigboardToWaza(input, outDir string) (Result, error) {
	return Convert(DeviceGigboard, DeviceWaza, input, outDir, "", "")
}

// WazaToGigboard reads a .tsl patch, plans it for the HeadRush Gigboard and
// writes the target .rig, returning the plan and what did not travel.
func WazaToGigboard(input, outDir string) (Result, error) {
	return Convert(DeviceWaza, DeviceGigboard, input, outDir, "", "")
}

// QCToGigboard reads a Quad Cortex .pb, plans it for the HeadRush Gigboard and
// writes the target .rig. The serial is the unit's own 9-character id, empty
// for a cloud file.
func QCToGigboard(input, outDir, serial string) (Result, error) {
	return Convert(DeviceQC, DeviceGigboard, input, outDir, "", serial)
}

// MooerToGigboard reads a .mo, plans it for the HeadRush Gigboard and writes the
// target .rig. The file's bytes name the Mooer model, whose own catalog an
// effect index refers to.
func MooerToGigboard(input, outDir string) (Result, error) {
	return Convert(DeviceMooer, DeviceGigboard, input, outDir, "", "")
}

// GigboardToMooer reads a .rig, plans it for the named Mooer model and writes
// the target .mo, returning the plan and what did not travel.
func GigboardToMooer(input, outDir, model string) (Result, error) {
	return Convert(DeviceGigboard, DeviceMooer, input, outDir, model, "")
}

// readMooer reads a .mo through the model its bytes identify.
func readMooer(input string) (xchange.Preset, error) {
	detection, err := mo.DetectMOFile(input)
	if err != nil {
		return xchange.Preset{}, err
	}
	preset, err := mo.ReadMOFile(detection.Model, input)
	if err != nil {
		return xchange.Preset{}, fmt.Errorf("read %s: %w", input, err)
	}
	return xmooer.Decode(detection.Model, preset)
}

// readGP200 reads a .prst into the neutral form.
func readGP200(input string) (xchange.Preset, error) {
	data, err := os.ReadFile(input) // #nosec G304 -- the caller names the preset to convert
	if err != nil {
		return xchange.Preset{}, err
	}
	preset, err := gp.Unmarshal(data)
	if err != nil {
		return xchange.Preset{}, fmt.Errorf("parse %s: %w", input, err)
	}
	return xgp200.Decode(preset)
}

// readNUX reads a NUX Mighty patch (.mppropatch / .mspatch) or a captured
// SysEx preset frame (.syx) into the neutral form.
func readNUX(input string) (xchange.Preset, error) {
	if strings.EqualFold(filepath.Ext(input), ".nuxqr") {
		preset, unit, err := nx.ReadQRFile(input)
		if err != nil {
			return xchange.Preset{}, fmt.Errorf("read %s: %w", input, err)
		}
		return xnux.DecodeWith(nuxTables(unit), preset)
	}
	preset, err := nx.ReadFile(input)
	if err != nil {
		return xchange.Preset{}, fmt.Errorf("read %s: %w", input, err)
	}
	return xnux.Decode(preset)
}

// nuxTables is the model catalogue of a Mighty unit: the shared Mighty tables
// for the Plug Pro and the Space, the unit's own for a guitar combo that runs a
// shorter list.
func nuxTables(m nx.Model) xnux.Tables {
	if strings.EqualFold(m.Name, "mighty40mk2") {
		return nx.Mighty40
	}
	return nx.Mighty
}

// readNUXMK2 reads a Mighty Amp QR link (.nuxqr) into the neutral form. The
// link carries the unit's own 113-byte payload, which is the shared Mighty
// payload's head bytes and slots, so it is read through the MKII catalog; a
// link of the Plug Pro family's other QR unit (the Mighty 40 MKII) is read
// through its own.
func readNUXMK2(input string) (xchange.Preset, error) {
	preset, _, err := mk2.ReadFile(input)
	if err != nil {
		return readNUX(input)
	}
	shared, err := mk2.Shared(preset)
	if err != nil {
		return xchange.Preset{}, fmt.Errorf("read %s: %w", input, err)
	}
	return xnux.DecodeWith(mk2.Mighty, shared)
}

// readTHR reads a .thrl6p into the neutral form.
func readTHR(input string) (xchange.Preset, error) {
	data, err := os.ReadFile(input) // #nosec G304 -- the caller names the preset to convert
	if err != nil {
		return xchange.Preset{}, err
	}
	spec, err := thrdevice.UnmarshalThrl6p(data)
	if err != nil {
		return xchange.Preset{}, fmt.Errorf("parse %s: %w", input, err)
	}
	return xthr.Decode(spec)
}

// readWaza reads the first patch of a .tsl backup into the neutral form.
func readWaza(input string) (xchange.Preset, error) {
	backup, err := wazadevice.ReadTSLFile(input)
	if err != nil {
		return xchange.Preset{}, fmt.Errorf("read %s: %w", input, err)
	}
	patches := backup.Patches()
	if len(patches) == 0 {
		return xchange.Preset{}, fmt.Errorf("%s holds no patch", input)
	}
	return xwaza.Decode(patches[0].Name, patches[0].ReadParams())
}

// readQC reads a Quad Cortex .pb into the neutral form.
func readQC(input, serial string) (xchange.Preset, error) {
	data, err := os.ReadFile(input) // #nosec G304 -- the caller names the preset to convert
	if err != nil {
		return xchange.Preset{}, err
	}
	preset, err := qcdevice.DecodePreset(serial, data)
	if err != nil {
		return xchange.Preset{}, fmt.Errorf("parse %s: %w", input, err)
	}
	return xqc.Decode(preset)
}

// toGP200 plans the neutral preset for the GP-200 and writes its .prst.
func toGP200(neutral xchange.Preset, outDir string) (Result, error) {
	report, err := plan.Build(neutral, DeviceGP200, ingredients.Lookup)
	if err != nil {
		return Result{}, err
	}
	encoded, err := xgp200.Encode(neutral, report)
	if err != nil {
		return Result{}, err
	}
	preset, rejected, err := gp.BuildPreset(encoded.Spec)
	if err != nil {
		return Result{}, err
	}
	data, err := preset.Marshal()
	if err != nil {
		return Result{}, err
	}
	path := filepath.Join(outDir, baseName(preset.PatchName)+gp.Default().FileExt)
	if err := fileutil.WriteFile(path, data); err != nil {
		return Result{}, err
	}
	return Result{
		Path: path, Source: neutral.Source, Target: DeviceGP200,
		Plan: report, Lost: append(encoded.Lost, rejected...), Verbatim: encoded.Verbatim,
	}, nil
}

// toNUX plans the neutral preset for the named NUX Mighty unit and writes its
// MightyAmp patch file.
func toNUX(neutral xchange.Preset, outDir, model string) (Result, error) {
	d, err := nuxModel(model)
	if err != nil {
		return Result{}, err
	}
	report, err := plan.Build(neutral, d.Name, ingredients.Lookup)
	if err != nil {
		return Result{}, err
	}
	encoded, err := xnux.EncodeWith(nuxTables(d), d.Name, neutral, report)
	if err != nil {
		return Result{}, err
	}
	path := filepath.Join(outDir, baseName(encoded.Preset.Name)+d.FileExt)
	if d.QRID != 0 {
		// a unit the MightyAmp app hands presets to as a QR link
		if err := nx.WriteQRFile(path, d, encoded.Preset); err != nil {
			return Result{}, err
		}
		return resultOf(neutral, d.Name, path, report, encoded.Lost, encoded.Verbatim), nil
	}
	if err := nx.WriteFile(path, encoded.Preset); err != nil {
		return Result{}, err
	}
	return resultOf(neutral, d.Name, path, report, encoded.Lost, encoded.Verbatim), nil
}

// nuxModel resolves the NUX Mighty unit a conversion writes into: the named
// one, or the default unit the cross-device mapping was built around.
func nuxModel(name string) (nx.Model, error) {
	return namedUnit(name, nx.ModelByName, nx.Default(), "NUX Mighty",
		func(m nx.Model) (bool, string) { return m.FileExchange, m.Display })
}

// namedUnit resolves the unit a conversion writes into: the one the caller
// named, or the family's default. A unit that exchanges no preset file is
// refused, since a conversion writes one.
func namedUnit[T any](name string, byName func(string) (T, bool), def T, family string,
	exchanges func(T) (bool, string)) (T, error) {
	if strings.TrimSpace(name) == "" {
		return def, nil
	}
	unit, ok := byName(name)
	if !ok {
		return unit, fmt.Errorf("unknown %s model %q; see device_list", family, name)
	}
	if writes, display := exchanges(unit); !writes {
		return unit, fmt.Errorf("the %s does not exchange preset files", display)
	}
	return unit, nil
}

// toNUXMK2 plans the neutral preset for the named Mighty Amp unit and writes
// its QR link.
func toNUXMK2(neutral xchange.Preset, outDir, model string) (Result, error) {
	d, err := mk2Model(model)
	if err != nil {
		return Result{}, err
	}
	report, err := plan.Build(neutral, d.Name, ingredients.Lookup)
	if err != nil {
		return Result{}, err
	}
	encoded, err := xnux.EncodeWith(mk2.Mighty, d.Name, neutral, report)
	if err != nil {
		return Result{}, err
	}
	preset, err := mk2.FromShared(encoded.Preset)
	if err != nil {
		return Result{}, err
	}
	path := filepath.Join(outDir, baseName(neutral.Name)+d.FileExt)
	if err := mk2.WriteFile(path, d, preset); err != nil {
		return Result{}, err
	}
	return resultOf(neutral, d.Name, path, report, encoded.Lost, encoded.Verbatim), nil
}

// resultOf reports a finished write: where the file went, what the plan made
// of the preset and what the target could not take.
func resultOf(neutral xchange.Preset, target, path string, report plan.Report, lost, verbatim []string) Result {
	return Result{
		Path: path, Source: neutral.Source, Target: target,
		Plan: report, Lost: lost, Verbatim: verbatim,
	}
}

// mk2Model resolves the Mighty Amp unit a conversion writes into: the named
// one, or the family's default unit.
func mk2Model(name string) (mk2.Model, error) {
	return namedUnit(name, mk2.ModelByName, mk2.Default(), "NUX Mighty Amp",
		func(m mk2.Model) (bool, string) { return m.FileExchange, m.Display })
}

// toTHR plans the neutral preset for the THR and writes its .thrl6p.
func toTHR(neutral xchange.Preset, outDir string) (Result, error) {
	report, err := plan.Build(neutral, DeviceTHR, ingredients.Lookup)
	if err != nil {
		return Result{}, err
	}
	encoded, err := xthr.Encode(neutral, report)
	if err != nil {
		return Result{}, err
	}
	path := filepath.Join(outDir, baseName(encoded.Spec.Name)+thrdevice.Default().FileExt)
	if err := fileutil.WriteFile(path, thrdevice.MarshalThrl6p(encoded.Spec)); err != nil {
		return Result{}, err
	}
	return Result{
		Path: path, Source: neutral.Source, Target: DeviceTHR,
		Plan: report, Lost: encoded.Lost, Verbatim: encoded.Verbatim,
	}, nil
}

// toWaza plans the neutral preset for the Waza Air and writes its .tsl.
func toWaza(neutral xchange.Preset, outDir string) (Result, error) {
	report, err := plan.Build(neutral, DeviceWaza, ingredients.Lookup)
	if err != nil {
		return Result{}, err
	}
	encoded, err := xwaza.Encode(neutral, report)
	if err != nil {
		return Result{}, err
	}
	tmpl, err := wazadevice.TemplatePatch()
	if err != nil {
		return Result{}, err
	}
	backup := wazadevice.NewBackup(encoded.Spec.Name)
	backup.SetPatches([]wazadevice.Patch{wazadevice.ApplySpec(tmpl, encoded.Spec)})
	path := filepath.Join(outDir, baseName(encoded.Spec.Name)+wazadevice.Default().FileExt)
	if err := wazadevice.WriteTSLFile(path, backup); err != nil {
		return Result{}, err
	}
	return Result{
		Path: path, Source: neutral.Source, Target: DeviceWaza,
		Plan: report, Lost: encoded.Lost, Verbatim: encoded.Verbatim,
	}, nil
}

// toMooer plans the neutral preset for the named Mooer model and writes its .mo.
func toMooer(neutral xchange.Preset, outDir, model string) (Result, error) {
	d, err := mooerModel(model)
	if err != nil {
		return Result{}, err
	}
	report, err := plan.Build(neutral, d.Name, ingredients.Lookup)
	if err != nil {
		return Result{}, err
	}
	encoded, err := xmooer.Encode(d, neutral, report)
	if err != nil {
		return Result{}, err
	}
	preset, err := d.BuildPreset(encoded.Spec)
	if err != nil {
		return Result{}, err
	}
	path := filepath.Join(outDir, baseName(preset.Name)+d.FileExt)
	if err := mo.WriteMOFile(d, path, preset); err != nil {
		return Result{}, err
	}
	return resultOf(neutral, d.Name, path, report, encoded.Lost, encoded.Verbatim), nil
}

// mooerModel resolves the Mooer device a conversion writes into: the named one,
// or the default model the cross-device mapping was built around.
func mooerModel(name string) (mo.Model, error) {
	return namedUnit(name, mo.ModelByName, mo.Default(), "Mooer",
		func(m mo.Model) (bool, string) { return m.FileExchange, m.Display })
}

// ReportText renders the conversion for a user: what mapped to what, and what
// did not travel.
func (r Result) ReportText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Mapped %s -> %s: %s\n", r.Source, r.Target, r.Path)
	for _, entry := range r.Plan.Entries {
		if entry.Matched {
			fmt.Fprintf(&b, "- %s (%s) -> %s\n", entry.Block, entry.Role, entry.Target)
		} else {
			fmt.Fprintf(&b, "- %s (%s): not mapped (%s)\n", entry.Block, entry.Role, entry.Reason)
		}
		if entry.Note != "" {
			fmt.Fprintf(&b, "  note: %s\n", entry.Note)
		}
		for _, knob := range entry.Dropped {
			fmt.Fprintf(&b, "  knob not carried: %s\n", knob)
		}
	}
	for _, lost := range r.Lost {
		fmt.Fprintf(&b, "not placed: %s\n", lost)
	}
	for _, verbatim := range r.Verbatim {
		fmt.Fprintf(&b, "copied at its value: %s\n", verbatim)
	}
	return b.String()
}

// toGigboard plans the neutral preset for the HeadRush Gigboard, encodes it and
// writes the .rig, so every source reaches that device one way.
func toGigboard(neutral xchange.Preset, outDir string) (Result, error) {
	report, err := plan.Build(neutral, gigboard.Device, ingredients.Lookup)
	if err != nil {
		return Result{}, err
	}
	encoded, err := gigboard.Encode(neutral, report)
	if err != nil {
		return Result{}, err
	}
	path, err := writeRig(encoded, outDir)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Path: path, Source: neutral.Source, Target: gigboard.Device,
		Plan: report, Lost: encoded.Lost, Verbatim: encoded.Verbatim,
	}, nil
}

// readGigboard reads a .rig into the neutral form.
func readGigboard(input string) (xchange.Preset, error) {
	file, err := readRigFile(input)
	if err != nil {
		return xchange.Preset{}, err
	}
	summary, err := rig.Describe(file)
	if err != nil {
		return xchange.Preset{}, fmt.Errorf("describe %s: %w", input, err)
	}
	return gigboard.Decode(summary)
}

// writeRig builds a .rig from an encoded tone and writes it into outDir.
func writeRig(encoded gigboard.Encoded, outDir string) (string, error) {
	builder, err := rig.NewBuilder(catalog.New())
	if err != nil {
		return "", err
	}
	file, err := builder.Build(encoded.Spec)
	if err != nil {
		return "", err
	}
	return file.Write(outDir)
}

func readRigFile(path string) (*rig.RigFile, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- the caller names the preset to convert
	if err != nil {
		return nil, err
	}
	var file rig.RigFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parse rig file: %w", err)
	}
	return &file, nil
}

func baseName(name string) string {
	if base := fileutil.SanitizeName(name); base != "" {
		return base
	}
	return "preset"
}
