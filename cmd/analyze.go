package cmd

import (
	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
)

func newAnalyzeCmd() *cobra.Command {
	var provenance audio.Provenance
	cmd := &cobra.Command{
		Use:   "analyze <file.wav>",
		Short: "Analyze a guitar or bass sample into a device-independent tone profile",
		Long:  "Analyze a monophonic guitar or bass recording into a tone profile: register, pickup position, harmonic structure, frequency balance, dynamics and time-based effects, in canonical units. The profile is the input for recipe design; pass --input and --pickup so the capture context is recorded with it.",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			profile, err := audio.AnalyzeFile(args[0], provenance)
			if err != nil {
				return err
			}
			return printJSON(profile)
		},
	}
	cmd.Flags().StringVar(&provenance.Input, "input", "", "capture chain: di, amp or mic")
	cmd.Flags().StringVar(&provenance.PickupPosition, "pickup", "", "pickup used: bridge, middle or neck")
	cmd.Flags().StringVar(&provenance.Note, "note", "", "free-form note about the sample")
	return cmd
}
