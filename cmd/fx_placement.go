package cmd

import (
	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/design"
)

func newFxPlacementCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "fx-placement",
		Args:  noArgs,
		Short: "Show where each effect category goes in each chain layout",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return printJSON(cmd.OutOrStdout(), design.PlacementGuide())
		},
	}
}
