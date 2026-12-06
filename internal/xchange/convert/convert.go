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

	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
	gp "github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	mo "github.com/d-led/guitar-modeler-mcp/internal/mooer"
	qcdevice "github.com/d-led/guitar-modeler-mcp/internal/qc"
	thrdevice "github.com/d-led/guitar-modeler-mcp/internal/thr"
	wazadevice "github.com/d-led/guitar-modeler-mcp/internal/waza"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/gigboard"
	xgp200 "github.com/d-led/guitar-modeler-mcp/internal/xchange/gp200"
	xmooer "github.com/d-led/guitar-modeler-mcp/internal/xchange/mooer"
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

// GigboardToGP200 reads a .rig, plans it for the Valeton GP-200 and writes the
// target .prst, returning the plan and what did not travel.
func GigboardToGP200(input, outDir string) (Result, error) {
	neutral, err := readGigboard(input)
	if err != nil {
		return Result{}, err
	}
	report, err := plan.Build(neutral, "gp200", ingredients.Lookup)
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
		Path:     path,
		Source:   neutral.Source,
		Target:   xgp200.Device,
		Plan:     report,
		Lost:     append(encoded.Lost, rejected...),
		Verbatim: encoded.Verbatim,
	}, nil
}

// GP200ToGigboard reads a .prst, plans it for the HeadRush Gigboard and writes
// the target .rig, returning the plan and what did not travel.
func GP200ToGigboard(input, outDir string) (Result, error) {
	data, err := os.ReadFile(input) // #nosec G304 -- the caller names the preset to convert
	if err != nil {
		return Result{}, err
	}
	preset, err := gp.Unmarshal(data)
	if err != nil {
		return Result{}, fmt.Errorf("parse %s: %w", input, err)
	}
	neutral, err := xgp200.Decode(preset)
	if err != nil {
		return Result{}, err
	}
	return toGigboard(neutral, outDir)
}

// GigboardToTHR reads a .rig, plans it for the Yamaha THR-II and writes the
// target .thrl6p, returning the plan and what did not travel.
func GigboardToTHR(input, outDir string) (Result, error) {
	neutral, err := readGigboard(input)
	if err != nil {
		return Result{}, err
	}
	report, err := plan.Build(neutral, xthr.Device, ingredients.Lookup)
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
		Path: path, Source: neutral.Source, Target: xthr.Device,
		Plan: report, Lost: encoded.Lost, Verbatim: encoded.Verbatim,
	}, nil
}

// THRToGigboard reads a .thrl6p, plans it for the HeadRush Gigboard and writes
// the target .rig, returning the plan and what did not travel.
func THRToGigboard(input, outDir string) (Result, error) {
	data, err := os.ReadFile(input) // #nosec G304 -- the caller names the preset to convert
	if err != nil {
		return Result{}, err
	}
	spec, err := thrdevice.UnmarshalThrl6p(data)
	if err != nil {
		return Result{}, fmt.Errorf("parse %s: %w", input, err)
	}
	neutral, err := xthr.Decode(spec)
	if err != nil {
		return Result{}, err
	}
	return toGigboard(neutral, outDir)
}

// GigboardToWaza reads a .rig, plans it for the BOSS Waza Air and writes the
// target .tsl, returning the plan and what did not travel.
func GigboardToWaza(input, outDir string) (Result, error) {
	neutral, err := readGigboard(input)
	if err != nil {
		return Result{}, err
	}
	report, err := plan.Build(neutral, xwaza.Device, ingredients.Lookup)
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
	path := filepath.Join(outDir, baseName(encoded.Spec.Name)+".tsl")
	if err := wazadevice.WriteTSLFile(path, backup); err != nil {
		return Result{}, err
	}
	return Result{
		Path: path, Source: neutral.Source, Target: xwaza.Device,
		Plan: report, Lost: encoded.Lost, Verbatim: encoded.Verbatim,
	}, nil
}

// WazaToGigboard reads a .tsl patch, plans it for the HeadRush Gigboard and
// writes the target .rig, returning the plan and what did not travel.
func WazaToGigboard(input, outDir string) (Result, error) {
	backup, err := wazadevice.ReadTSLFile(input)
	if err != nil {
		return Result{}, fmt.Errorf("read %s: %w", input, err)
	}
	patches := backup.Patches()
	if len(patches) == 0 {
		return Result{}, fmt.Errorf("%s holds no patch", input)
	}
	neutral, err := xwaza.Decode(patches[0].Name, patches[0].ReadParams())
	if err != nil {
		return Result{}, err
	}
	return toGigboard(neutral, outDir)
}

// QCToGigboard reads a Quad Cortex .pb, plans it for the HeadRush Gigboard and
// writes the target .rig. The serial is the unit's own 9-character id, empty
// for a cloud file.
func QCToGigboard(input, outDir, serial string) (Result, error) {
	data, err := os.ReadFile(input) // #nosec G304 -- the caller names the preset to convert
	if err != nil {
		return Result{}, err
	}
	preset, err := qcdevice.DecodePreset(serial, data)
	if err != nil {
		return Result{}, fmt.Errorf("parse %s: %w", input, err)
	}
	neutral, err := xqc.Decode(preset)
	if err != nil {
		return Result{}, err
	}
	return toGigboard(neutral, outDir)
}

// MooerToGigboard reads a .mo, plans it for the HeadRush Gigboard and writes the
// target .rig. The file's bytes name the Mooer model, whose own catalog an
// effect index refers to.
func MooerToGigboard(input, outDir string) (Result, error) {
	detection, err := mo.DetectMOFile(input)
	if err != nil {
		return Result{}, err
	}
	preset, err := mo.ReadMOFile(detection.Model, input)
	if err != nil {
		return Result{}, fmt.Errorf("read %s: %w", input, err)
	}
	neutral, err := xmooer.Decode(detection.Model, preset)
	if err != nil {
		return Result{}, err
	}
	return toGigboard(neutral, outDir)
}

// GigboardToMooer reads a .rig, plans it for the named Mooer model and writes
// the target .mo, returning the plan and what did not travel.
func GigboardToMooer(input, outDir, model string) (Result, error) {
	d, err := mooerModel(model)
	if err != nil {
		return Result{}, err
	}
	neutral, err := readGigboard(input)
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
	return Result{
		Path: path, Source: neutral.Source, Target: d.Name,
		Plan: report, Lost: encoded.Lost, Verbatim: encoded.Verbatim,
	}, nil
}

// mooerModel resolves the Mooer device a conversion writes into: the named one,
// or the default model the cross-device mapping was built around.
func mooerModel(name string) (mo.Model, error) {
	if strings.TrimSpace(name) == "" {
		return mo.Default(), nil
	}
	d, ok := mo.ModelByName(name)
	if !ok {
		return mo.Model{}, fmt.Errorf("unknown Mooer model %q; see device_list", name)
	}
	if !d.FileExchange {
		return mo.Model{}, fmt.Errorf("the %s does not exchange preset files", d.Display)
	}
	return d, nil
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
