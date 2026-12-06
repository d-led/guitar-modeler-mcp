package tools

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/mooer"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

func (r *Registrar) mapIngredients(args map[string]any) (string, error) {
	srcName := argString(args, "source_device")
	tgtName := argString(args, "target_device")
	if srcName == "" || tgtName == "" {
		return "", fmt.Errorf("source_device and target_device are required")
	}
	src, err := ingredients.Lookup(srcName)
	if err != nil {
		return "", err
	}
	tgt, err := ingredients.Lookup(tgtName)
	if err != nil {
		return "", err
	}
	blocks := argStrings(args["blocks"])
	if len(blocks) == 0 {
		return "", fmt.Errorf("blocks is required: the source preset's block names")
	}
	plan, err := cookbook.Map(src, tgt, tgtName, blocks)
	if err != nil {
		return "", err
	}
	return marshal(plan)
}

func (r *Registrar) mapPreset(args map[string]any) (string, error) {
	input := argString(args, "input_file")
	if input == "" {
		return "", fmt.Errorf("input_file is required")
	}
	outDir := argString(args, "output_dir")
	if outDir == "" {
		outDir = filepath.Dir(input)
	}
	target := strings.ToLower(strings.TrimSpace(argString(args, "target_device")))
	if strings.EqualFold(filepath.Ext(input), ".pb") {
		if target != "" && target != "gigboard" {
			return "", fmt.Errorf("a .pb maps back to a Gigboard .rig; target_device applies to a .rig source")
		}
		return qcConversionReport(input, outDir, argString(args, "serial"))
	}
	return r.mapPresetTo(input, outDir, target, argString(args, "target_model"))
}

func qcConversionReport(input, outDir, serial string) (string, error) {
	result, err := convert.QCToGigboard(input, outDir, serial)
	if err != nil {
		return "", err
	}
	return result.ReportText(), nil
}

func (r *Registrar) mapPresetTo(input, outDir, target, targetModel string) (string, error) {
	if handled, out, err := r.mapPresetFile(input, outDir, target); handled {
		return out, err
	}
	switch target {
	case "", "mooer":
		return r.gigboardToMooerPreset(input, outDir, targetModel)
	case "gp200":
		return conversionReport(convert.GigboardToGP200, input, outDir)
	case "thr":
		return conversionReport(convert.GigboardToTHR, input, outDir)
	case "wazaair":
		return conversionReport(convert.GigboardToWaza, input, outDir)
	default:
		return "", fmt.Errorf("unknown target_device %q (want mooer, gp200, thr or wazaair)", target)
	}
}

func (r *Registrar) mapPresetFile(input, outDir, target string) (handled bool, out string, err error) {
	converters := map[string]func(string, string) (convert.Result, error){
		".prst":   convert.GP200ToGigboard,
		".thrl6p": convert.THRToGigboard,
		".tsl":    convert.WazaToGigboard,
	}
	ext := strings.ToLower(filepath.Ext(input))
	if ext == ".mo" {
		if target != "" {
			return true, "", fmt.Errorf("a .mo is always mapped back to a Gigboard .rig; target_device applies to a .rig source")
		}
		out, err := r.mooerToGigboardRig(input, outDir)
		return true, out, err
	}
	convertFn, ok := converters[ext]
	if !ok {
		return false, "", nil
	}
	if target != "" && target != "gigboard" {
		return true, "", fmt.Errorf("a %s maps back to a Gigboard .rig; target_device applies to a .rig source", ext)
	}
	out, err = conversionReport(convertFn, input, outDir)
	return true, out, err
}

func conversionReport(convertFn func(string, string) (convert.Result, error), input, outDir string) (string, error) {
	result, err := convertFn(input, outDir)
	if err != nil {
		return "", err
	}
	return result.ReportText(), nil
}

func (r *Registrar) mooerToGigboardRig(input, outDir string) (string, error) {
	return conversionReport(convert.MooerToGigboard, input, outDir)
}

func (r *Registrar) gigboardToMooerPreset(input, outDir, targetModel string) (string, error) {
	m, err := mooerTarget(targetModel)
	if err != nil {
		return "", err
	}
	result, err := convert.GigboardToMooer(input, outDir, m.Name)
	if err != nil {
		return "", err
	}
	return result.ReportText() + mooerBankHint(m), nil
}

func mooerTarget(name string) (mooer.Model, error) {
	if name == "" {
		name = "ge150pro"
	}
	m, ok := mooer.ModelByName(name)
	if !ok {
		return mooer.Model{}, fmt.Errorf("unknown Mooer model %q; see device_list", name)
	}
	if !m.FileExchange {
		return mooer.Model{}, fmt.Errorf("the %s does not exchange preset files", m.Display)
	}
	return m, nil
}

func (r *Registrar) registerMapTools(s *mcp.Server) {
	s.Register(mcp.Tool{
		Name:        "map_preset",
		Description: "Map a whole preset between devices. A .rig writes a Mooer preset in the layout of the model named by target_model (default ge150pro); with target_device=gp200 it writes a Valeton GP-200 .prst, target_device=thr a Yamaha THR-II .thrl6p, and target_device=wazaair a BOSS Waza Air .tsl. A .mo maps back to a Gigboard .rig through the model its bytes identify; a .prst, .thrl6p or .tsl maps back to a Gigboard .rig; a Quad Cortex .pb maps back to a Gigboard .rig when the unit's serial is given (empty for a cloud file). Every whole-preset conversion goes through the neutral form and returns a report of what did not travel: blocks with no counterpart, knobs the target has no knob for, and blocks the target had already filled. A knob value is copied when both sides measure it the same way, or as its dial position when the source value is unitless and the target knob is a percentage; anything else is reported rather than guessed. For other device pairs use map_ingredients to port the blocks.",
		InputSchema: objectSchema(map[string]any{
			"input_file":    stringSchema("Path to the source preset (.rig, .mo, .prst, .thrl6p, .tsl or .pb)."),
			"output_dir":    stringSchema("Directory to write the target into (default: the source file's directory)."),
			"target_device": stringSchema("Device to write a .rig into: mooer (default), gp200, thr or wazaair. Ignored for .mo, .prst, .thrl6p, .tsl and .pb sources, which always map back to a Gigboard .rig."),
			"target_model":  stringSchema("Mooer model to write when the target is mooer: ge150pro (default), ge200, ge150 or ge100pro."),
			"serial":        stringSchema("The Quad Cortex's 9-character serial, needed to decrypt a .pb; empty for a cloud file."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.mapPreset(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "map_ingredients",
		Description: "Port a preset's blocks from one modeler to another by matching their \"ingredients\" (kind + feature tags such as drive, delay, pitch, tape) algorithmically — no agent guessing. Given the source device, target device and the source block names, it returns a mapping table with a score and reason per block, a per-block knob mapping (source/target/canonical parameter names), plus overall and per-kind coverage. Mismatches are listed, never silently dropped. A block whose on-device role does not travel carries a `hints` note (e.g. the Waza Air's FLAT, which stands in for the Air's missing bass amp: the hint names the target's own bass amps, so porting a bass tone does not land on the target's neutral position). Device names come from device_list.",
		InputSchema: objectSchema(map[string]any{
			"source_device": stringSchema("Source device name (gigboard, ge200, ge150pro, ge150, ge100pro, wazaair, thr, thr10, thr10c, thr10x, gp200, gp200lt, quad-cortex)."),
			"target_device": stringSchema("Target device name, same list as source_device."),
			"blocks":        arraySchema("The source preset's block names, in signal order.", stringSchema("One block name.")),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.mapIngredients(args)
		},
	})
}
