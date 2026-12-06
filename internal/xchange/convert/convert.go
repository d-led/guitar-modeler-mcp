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
	qcdevice "github.com/d-led/guitar-modeler-mcp/internal/qc"
	thrdevice "github.com/d-led/guitar-modeler-mcp/internal/thr"
	wazadevice "github.com/d-led/guitar-modeler-mcp/internal/waza"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/gigboard"
	xgp200 "github.com/d-led/guitar-modeler-mcp/internal/xchange/gp200"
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
	file, err := readRigFile(input)
	if err != nil {
		return Result{}, err
	}
	summary, err := rig.Describe(file)
	if err != nil {
		return Result{}, fmt.Errorf("describe %s: %w", input, err)
	}
	neutral, err := gigboard.Decode(summary)
	if err != nil {
		return Result{}, err
	}
	report, err := plan.Build(neutral, "gp200")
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
	report, err := plan.Build(neutral, "gigboard")
	if err != nil {
		return Result{}, err
	}
	encoded, err := gigboard.Encode(neutral, report)
	if err != nil {
		return Result{}, err
	}
	builder, err := rig.NewBuilder(catalog.New())
	if err != nil {
		return Result{}, err
	}
	file, err := builder.Build(encoded.Spec)
	if err != nil {
		return Result{}, err
	}
	path, err := file.Write(outDir)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Path:     path,
		Source:   neutral.Source,
		Target:   gigboard.Device,
		Plan:     report,
		Lost:     encoded.Lost,
		Verbatim: encoded.Verbatim,
	}, nil
}

// GigboardToTHR reads a .rig, plans it for the Yamaha THR-II and writes the
// target .thrl6p, returning the plan and what did not travel.
func GigboardToTHR(input, outDir string) (Result, error) {
	file, err := readRigFile(input)
	if err != nil {
		return Result{}, err
	}
	summary, err := rig.Describe(file)
	if err != nil {
		return Result{}, fmt.Errorf("describe %s: %w", input, err)
	}
	neutral, err := gigboard.Decode(summary)
	if err != nil {
		return Result{}, err
	}
	report, err := plan.Build(neutral, xthr.Device)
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
	report, err := plan.Build(neutral, gigboard.Device)
	if err != nil {
		return Result{}, err
	}
	encoded, err := gigboard.Encode(neutral, report)
	if err != nil {
		return Result{}, err
	}
	builder, err := rig.NewBuilder(catalog.New())
	if err != nil {
		return Result{}, err
	}
	file, err := builder.Build(encoded.Spec)
	if err != nil {
		return Result{}, err
	}
	path, err := file.Write(outDir)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Path: path, Source: neutral.Source, Target: gigboard.Device,
		Plan: report, Lost: encoded.Lost, Verbatim: encoded.Verbatim,
	}, nil
}

// GigboardToWaza reads a .rig, plans it for the BOSS Waza Air and writes the
// target .tsl, returning the plan and what did not travel.
func GigboardToWaza(input, outDir string) (Result, error) {
	file, err := readRigFile(input)
	if err != nil {
		return Result{}, err
	}
	summary, err := rig.Describe(file)
	if err != nil {
		return Result{}, fmt.Errorf("describe %s: %w", input, err)
	}
	neutral, err := gigboard.Decode(summary)
	if err != nil {
		return Result{}, err
	}
	report, err := plan.Build(neutral, xwaza.Device)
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
	report, err := plan.Build(neutral, gigboard.Device)
	if err != nil {
		return Result{}, err
	}
	encoded, err := gigboard.Encode(neutral, report)
	if err != nil {
		return Result{}, err
	}
	builder, err := rig.NewBuilder(catalog.New())
	if err != nil {
		return Result{}, err
	}
	file, err := builder.Build(encoded.Spec)
	if err != nil {
		return Result{}, err
	}
	path, err := file.Write(outDir)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Path: path, Source: neutral.Source, Target: gigboard.Device,
		Plan: report, Lost: encoded.Lost, Verbatim: encoded.Verbatim,
	}, nil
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
	report, err := plan.Build(neutral, gigboard.Device)
	if err != nil {
		return Result{}, err
	}
	encoded, err := gigboard.Encode(neutral, report)
	if err != nil {
		return Result{}, err
	}
	builder, err := rig.NewBuilder(catalog.New())
	if err != nil {
		return Result{}, err
	}
	file, err := builder.Build(encoded.Spec)
	if err != nil {
		return Result{}, err
	}
	path, err := file.Write(outDir)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Path: path, Source: neutral.Source, Target: gigboard.Device,
		Plan: report, Lost: encoded.Lost, Verbatim: encoded.Verbatim,
	}, nil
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
