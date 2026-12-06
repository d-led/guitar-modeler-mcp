package cmd

import (
	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
)

func newCompareCmd() *cobra.Command {
	var (
		input      string
		pickup     string
		channel    string
		start      float64
		duration   float64
		maxSeconds float64
	)
	cmd := &cobra.Command{
		Use:   "compare <a.wav> <b.wav>",
		Short: "Null-test two recordings: is this the same take with only the level moved?",
		Long:  "Null-test two recordings of the same take, such as a reamp or a bounce against its source. Both are analyzed with the same capture kind, every gain-invariant measurement is compared against its own repeatability, and the level difference is reported in LU and dB. `same: false` names the entries that moved, so a tone change is not mistaken for a level change; a field one recording cannot show makes the verdict false rather than optimistic.",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			kind, err := audio.ParseInputKind(input)
			if err != nil {
				return err
			}
			channelKind, err := audio.ParseChannelKind(channel)
			if err != nil {
				return err
			}
			provenance := audio.Provenance{Input: kind, PickupPosition: pickup}
			opts := audio.FileOptions{
				Channel:             channelKind,
				Start:               audio.Seconds(start),
				Length:              audio.Seconds(duration),
				MaxEstimatedSeconds: maxSeconds,
			}
			a, err := audio.AnalyzeFile(cmd.Context(), args[0], provenance, opts)
			if err != nil {
				return err
			}
			b, err := audio.AnalyzeFile(cmd.Context(), args[1], provenance, opts)
			if err != nil {
				return err
			}
			return printJSON(cmd.OutOrStdout(), audio.Compare(a, b))
		},
	}
	cmd.Flags().StringVar(&input, "input", "", "capture kind of both files: di, amp, mic, or mix (mix skips pitch and pickup)")
	cmd.Flags().StringVar(&pickup, "pickup", "", "pickup used in both files: bridge, middle or neck")
	cmd.Flags().StringVar(&channel, "channel", "", "channel to read in both files: mix (default), left, right or side")
	cmd.Flags().Float64Var(&start, "start", 0, "skip this many seconds of both files")
	cmd.Flags().Float64Var(&duration, "duration", 0, "compare only this many seconds after --start (0 = to the end)")
	cmd.Flags().Float64Var(&maxSeconds, "max-seconds", audio.DefaultMaxEstimatedSeconds, "refuse a file whose estimated analysis time exceeds this many seconds")
	return cmd
}
