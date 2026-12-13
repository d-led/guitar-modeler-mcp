package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/chain"
	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

// validateReport is what `validate` prints: whether the chain plays, and every
// reason it does not.
type validateReport struct {
	Name     string          `json:"name,omitempty"`
	Source   string          `json:"source"`
	Playable bool            `json:"playable"`
	Findings []chain.Finding `json:"findings,omitempty"`
}

func newValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate <preset>",
		Short: "Say whether a preset's chain will play as drawn, and why not",
		Long: "Read a preset in any format this tool understands and check its chain against the " +
			"rules a device plays by: one amp, its cab after it, and - on a device whose chain has " +
			"one slot per block - one of each model. A chain that splits into lanes is judged by its " +
			"paths instead: two amps in parallel are a rig somebody meant, but every lane has to " +
			"rejoin the chain and a cab still needs an amp before it. A finding is " +
			"not a decode error - the file may well load - so the report says what would not " +
			"play, in the terms a player uses.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runValidate(cmd, args[0])
		},
	}
}

// runValidate reads the preset, checks the chain and refuses with the first
// finding, so a script sees a non-zero exit for a chain that will not play.
func runValidate(cmd *cobra.Command, path string) error {
	preset, err := convert.Read(convert.SourceDevice(path), path, "")
	if err != nil {
		return err
	}
	findings := chain.Check(preset, chain.Options{FixedChain: devices.FixedChain(preset.Source)})
	report := validateReport{
		Name:     preset.Name,
		Source:   preset.Source,
		Playable: len(findings) == 0,
		Findings: findings,
	}
	if err := printJSON(cmd.OutOrStdout(), report); err != nil {
		return err
	}
	if len(findings) > 0 {
		return fmt.Errorf("%s will not play as drawn: %s", path, findings[0].Why)
	}
	return nil
}
