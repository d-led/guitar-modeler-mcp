package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

func newDiffCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "diff <a.rig> <b.rig>",
		Short: "Diff two .rig files field by field, keyed by JSON path",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := bothRigs(args); err != nil {
				return err
			}
			a, err := readRigFile(args[0])
			if err != nil {
				return err
			}
			b, err := readRigFile(args[1])
			if err != nil {
				return err
			}
			diff, err := rig.DiffRigs(a, b)
			if err != nil {
				return err
			}
			return printJSON(cmd.OutOrStdout(), diff)
		},
	}
}

// bothRigs refuses a file that is another device's preset before it is parsed:
// read as JSON it says "invalid character", which names the symptom rather than
// the mistake a reader can act on.
func bothRigs(args []string) error {
	for _, path := range args {
		if device, ok := convert.DeclaredSource(path); ok && device != convert.DeviceGigboard {
			return fmt.Errorf("diff compares two .rig files, and %s is a %s preset; read both into the neutral form to compare another device's presets",
				path, device)
		}
	}
	return nil
}
