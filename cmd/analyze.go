package cmd

import (
	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
)

func newAnalyzeCmd() *cobra.Command {
	var (
		provenance   audio.Provenance
		maxSeconds   float64
		estimateOnly bool
	)
	cmd := &cobra.Command{
		Use:   "analyze <file.wav>",
		Short: "Analyze a guitar or bass sample into a device-independent tone profile",
		Long:  "Analyze a monophonic guitar or bass recording into a tone profile: register, pickup position, harmonic structure, frequency balance, dynamics and time-based effects, in canonical units. The profile is the input for recipe design; pass --input and --pickup so the capture context is recorded with it.\n\nThe cost is estimated before the analysis runs; a sample whose estimate exceeds --max-seconds is refused rather than started.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if estimateOnly {
				signal, err := audio.OpenWAV(args[0])
				if err != nil {
					return err
				}
				return printJSON(audio.EstimateWork(signal, audio.DefaultConfig))
			}
			profile, err := audio.AnalyzeFile(cmd.Context(), args[0], provenance, maxSeconds)
			if err != nil {
				return err
			}
			return printJSON(profile)
		},
	}
	cmd.Flags().StringVar(&provenance.Input, "input", "", "capture chain: di, amp or mic")
	cmd.Flags().StringVar(&provenance.PickupPosition, "pickup", "", "pickup used: bridge, middle or neck")
	cmd.Flags().StringVar(&provenance.Note, "note", "", "free-form note about the sample")
	cmd.Flags().Float64Var(&maxSeconds, "max-seconds", audio.DefaultMaxEstimatedSeconds, "refuse a sample whose estimated analysis time exceeds this many seconds")
	cmd.Flags().BoolVar(&estimateOnly, "estimate-only", false, "print the runtime estimate without analysing")
	return cmd
}
