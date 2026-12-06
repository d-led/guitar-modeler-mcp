package cmd

import (
	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/voicing"
)

func newAnalyzeCmd() *cobra.Command {
	var (
		input        string
		pickup       string
		note         string
		maxSeconds   float64
		estimateOnly bool
		recipeOut    bool
		suggestOut   bool
		describeOut  bool
	)
	cmd := &cobra.Command{
		Use:   "analyze <file.wav>",
		Short: "Analyze a guitar or bass sample into a device-independent tone profile",
		Long:  "Analyze a short guitar or bass recording into a tone profile: register, pickup position, harmonic structure, frequency balance (and how far the recording itself extends), dynamics, time-based effects and the delivery level (integrated LUFS, true peak, loudness range), in canonical units.\n\nExpected audio: 5-30 s of one instrument, single notes or a monophonic phrase, DI or close-mic, with no backing track. For a full band sample pass --input mix: pitch, pickup and instrument class are then skipped, and only tone, dynamics and effects are reported.\n\nFormats: WAV, RF64 and FLAC. The cost is estimated before the analysis runs; a sample whose estimate exceeds --max-seconds is refused rather than started.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			kind, err := audio.ParseInputKind(input)
			if err != nil {
				return err
			}
			provenance := audio.Provenance{Input: kind, PickupPosition: pickup, Note: note}

			if estimateOnly || describeOut {
				signal, err := audio.OpenAudio(args[0])
				if err != nil {
					return err
				}
				if describeOut {
					return printJSON(cmd.OutOrStdout(), audio.Describe(signal))
				}
				return printJSON(cmd.OutOrStdout(), audio.EstimateWork(signal, provenance, audio.DefaultConfig))
			}
			profile, err := audio.AnalyzeFile(cmd.Context(), args[0], provenance, maxSeconds)
			if err != nil {
				return err
			}
			if recipeOut {
				return printJSON(cmd.OutOrStdout(), recipe.FromProfile(profile))
			}
			if suggestOut {
				return printJSON(cmd.OutOrStdout(), voicing.Suggest(profile))
			}
			return printJSON(cmd.OutOrStdout(), profile)
		},
	}
	cmd.Flags().StringVar(&input, "input", "", "capture kind: di, amp, mic, or mix (mix skips pitch and pickup)")
	cmd.Flags().StringVar(&pickup, "pickup", "", "pickup used: bridge, middle or neck")
	cmd.Flags().StringVar(&note, "note", "", "free-form note about the sample")
	cmd.Flags().Float64Var(&maxSeconds, "max-seconds", audio.DefaultMaxEstimatedSeconds, "refuse a sample whose estimated analysis time exceeds this many seconds")
	cmd.Flags().BoolVar(&estimateOnly, "estimate-only", false, "print the runtime estimate without analysing")
	cmd.Flags().BoolVar(&recipeOut, "recipe", false, "print the device-independent recipe instead of the raw profile")
	cmd.Flags().BoolVar(&suggestOut, "suggest", false, "print the front-panel knobs the profile implies, with reasons, caveats and a per-device view")
	cmd.Flags().BoolVar(&describeOut, "describe", false, "print the recording's shape (timeline, stops, envelope repeat lags) and delivery level without measuring a tone")
	return cmd
}
