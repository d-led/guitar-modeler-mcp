package cmd

import (
	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/spf13/cobra"
)

// supportedDevices is the shared device registry, so the CLI and the
// MCP device_list agree on which devices exist and in what order.
func supportedDevices() []devices.Info {
	return devices.All()
}

func newDeviceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "device",
		Short: "List the devices the tool can target",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List supported devices",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return printJSON(cmd.OutOrStdout(), supportedDevices())
		},
	})
	return cmd
}
