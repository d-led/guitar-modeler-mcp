package tools

import (
	"context"
	"fmt"
	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/mooer"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
	"path/filepath"
	"strings"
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
	source := convert.SourceDevice(input)
	target := strings.ToLower(strings.TrimSpace(argString(args, "target_device")))
	if target == "" {
		target = convert.DefaultTarget(source)
	}
	requested := argString(args, "target_model")
	// A preset can move between two models of one family - a GE200 file onto a GE150
	// Pro - but the model has to be named, or there is nothing to move to and the
	// map would be a copy under another name.
	if devices.ID(source) == devices.ID(target) && strings.TrimSpace(requested) == "" {
		return "", fmt.Errorf("the source and the target are both %s: name the model it goes to with target_model",
			devices.Describe(target))
	}
	target, requested = devices.WriteTarget(target, requested)
	result, err := convert.Convert(source, target, input, outDir, requested, argString(args, "serial"))
	if err != nil {
		return "", err
	}
	report := result.ReportText()
	if target == convert.DeviceMooer {
		m, err := mooerTarget(argString(args, "target_model"))
		if err != nil {
			return "", err
		}
		report += mooerBankHint(m)
	}
	return report, nil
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
		Description: "Map a whole preset between devices: the source file says what it is, and target_device says where it goes. Any supported pair works - a .rig, .mo, .prst, .thrl6p, .tsl or NUX patch is read into the neutral form and written as target_device=gigboard, mooer (in the layout of target_model, default ge150pro), gp200, thr, wazaair, nux or nux-mk2; a same-family model moves a Mooer preset between models. The Quad Cortex is a source only, because it takes presets through Cortex Cloud, so a .pb maps back out when the unit's serial is given (empty for a cloud file). Without target_device a .rig goes to a Mooer preset and anything else goes back to a Gigboard .rig. Every conversion returns a report of what did not travel: blocks with no counterpart, knobs the target has no knob for, and blocks the target had already filled. A knob value is copied when both sides measure it the same way, or as its dial position when the source value is unitless and the target knob is a percentage; anything else is reported rather than guessed. For block-level porting use map_ingredients.",
		InputSchema: objectSchema(map[string]any{
			"input_file":    stringSchema("Path to the source preset (.rig, .mo, .prst, .thrl6p, .tsl or .pb)."),
			"output_dir":    stringSchema("Directory to write the target into (default: the source file's directory)."),
			"target_device": stringSchema("Device to write: gigboard, mooer, gp200, thr, wazaair, nux (the Mighty Plug Pro and Space, a .mppropatch/.mspatch) or nux-mk2 (the Mighty Lite MKII and 8BT MKII, a .nuxqr QR link). Defaults to mooer for a .rig and to gigboard for any other source."),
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
			"source_device": stringSchema("Source device name (gigboard, ge200, ge150pro, ge150, ge100pro, wazaair, thr, thr10, thr10c, thr10x, gp200, gp200lt, nux, nux-mk2, quad-cortex). nux is the Mighty Plug Pro and Space, nux-mk2 the Mighty Lite MKII and 8BT MKII."),
			"target_device": stringSchema("Target device name, same list as source_device."),
			"blocks":        arraySchema("The source preset's block names, in signal order.", stringSchema("One block name.")),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.mapIngredients(args)
		},
	})
}
