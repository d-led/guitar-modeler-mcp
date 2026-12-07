package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

func newReadCmd() *cobra.Command {
	var device, serial string
	cmd := &cobra.Command{
		Use:   "read <preset>",
		Short: "Read any preset into the neutral form every device can be written from",
		Long: "Read a preset file this tool understands - a Gigboard .rig, a Mooer .mo, a GP-200 " +
			".prst, a THR .thrl6p, a Waza .tsl, a Quad Cortex .pb or an .ir.json - and print it in " +
			"the neutral form: the chain, each block with its parameters in canonical units, and " +
			"the hint the block was chosen from. `decode` shows a Gigboard rig's own summary; this " +
			"shows the form a conversion starts from, whichever device the file came off.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRead(cmd, args[0], device, serial)
		},
	}
	cmd.Flags().StringVarP(&device, "device", "d", "",
		"source device, when the file's extension does not say it: "+strings.Join(convert.Sources(), ", "))
	cmd.Flags().StringVar(&serial, "serial", "", "the Quad Cortex unit's serial, which its .pb files need")
	return cmd
}

// runRead decodes the file into the neutral preset and prints it.
func runRead(cmd *cobra.Command, path, device, serial string) error {
	source := device
	if source == "" {
		source = convert.SourceDevice(path)
	}
	preset, err := convert.Read(source, path, serial)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	return printJSON(cmd.OutOrStdout(), preset)
}
