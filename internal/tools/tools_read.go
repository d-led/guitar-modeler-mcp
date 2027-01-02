package tools

import (
	"context"
	"fmt"

	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

func (r *Registrar) registerReadTool(s *mcp.Server) {
	s.Register(mcp.Tool{
		Name: "read_preset",
		Description: "Read any preset this tool decodes - Gigboard .rig, Mooer .mo, GP-200 .prst, " +
			"THR .thrl6p, Waza .tsl, Quad Cortex .pb or a neutral .ir.json - into the neutral form: " +
			"the chain, every block's parameters in canonical units, and each block's hint. Use it " +
			"to see what a file holds before translating or editing it; the per-device readers " +
			"answer in that device's own vocabulary instead.",
		InputSchema: objectSchema(map[string]any{
			"preset_file": stringSchema("Path to the preset to read."),
			"device":      stringSchema("Optional source device, when the extension does not say: gigboard, mooer, gp200, thr, wazaair, nux, nux-mk2, quad-cortex or ir."),
			"serial":      stringSchema("The Quad Cortex unit's serial, which its .pb files need."),
		}),
		Handler: r.readPreset,
	})
}

// readPreset prints the file in the neutral form, which is what every conversion
// starts from.
func (r *Registrar) readPreset(_ context.Context, args map[string]any) (string, error) {
	path := argString(args, "preset_file")
	if path == "" {
		return "", fmt.Errorf("preset_file is required")
	}
	source := argString(args, "device")
	if source == "" {
		source = convert.SourceDevice(path)
	}
	preset, err := convert.Read(source, path, argString(args, "serial"))
	if err != nil {
		return "", err
	}
	return marshal(preset)
}
