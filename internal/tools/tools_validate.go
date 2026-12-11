package tools

import (
	"context"
	"fmt"

	"github.com/d-led/guitar-modeler-mcp/internal/chain"
	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

func (r *Registrar) registerValidateTool(s *mcp.Server) {
	s.Register(mcp.Tool{
		Name: "validate_preset",
		Description: "Check a preset's chain against the rules a device plays by - one amp, its cab " +
			"after it, one of each model - and name what would not play and why. Reads any format " +
			"this tool can decode. A finding is not a read error: the file may load and still make " +
			"a chain no speaker takes.",
		InputSchema: objectSchema(map[string]any{
			"preset_file": stringSchema("Path to the preset to check."),
			"device":      stringSchema("Optional source device, when the extension does not say: gigboard, mooer, gp200, thr, wazaair, quad-cortex or ir."),
		}),
		Handler: r.validatePreset,
	})
}

// validatePreset reads the preset and reports what its chain would not do.
func (r *Registrar) validatePreset(_ context.Context, args map[string]any) (string, error) {
	path := argString(args, "preset_file")
	if path == "" {
		return "", fmt.Errorf("preset_file is required")
	}
	source := argString(args, "device")
	if source == "" {
		source = convert.SourceDevice(path)
	}
	preset, err := convert.Read(source, path, "")
	if err != nil {
		return "", err
	}
	findings := chain.Check(preset, chain.Options{FixedChain: devices.FixedChain(preset.Source)})
	return marshal(map[string]any{
		"name":     preset.Name,
		"source":   preset.Source,
		"playable": len(findings) == 0,
		"findings": findings,
	})
}
