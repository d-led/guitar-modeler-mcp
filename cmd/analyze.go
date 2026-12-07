package cmd

import (
	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/voicing"
)

// analyzeFlags are the analyze command's inputs.
type analyzeFlags struct {
	input        string
	pickup       string
	channel      string
	note         string
	start        float64
	duration     float64
	maxSeconds   float64
	estimateOnly bool
	recipeOut    bool
	suggestOut   bool
	describeOut  bool
}

func newAnalyzeCmd() *cobra.Command {
	var flags analyzeFlags
	cmd := &cobra.Command{
		Use:   "analyze <file.wav>",
		Short: "Analyze a guitar or bass sample into a device-independent tone profile",
		Long:  "Analyze a short guitar or bass recording into a tone profile: register, pickup position, harmonic structure, frequency balance (and how far the recording itself extends), dynamics, time-based effects and the delivery level (integrated LUFS, true peak, loudness range), in canonical units.\n\nExpected audio: 5-30 s of one instrument, single notes or a monophonic phrase, DI or close-mic, with no backing track. For a full band sample pass --input mix: pitch, pickup and instrument class are then skipped, and only tone, dynamics and effects are reported. A mix whose guitar is panned can be measured on its side channel (--channel side), which cancels what the two sides share.\n\nFormats: WAV, RF64 and FLAC. The cost is estimated before the analysis runs; a sample whose estimate exceeds --max-seconds is refused rather than started.\n\nEffects are measured, never inferred, and fx.unmeasured says where the recording did not let them be: delay from the repeats when they separate or from the spectral comb the echo carves when they do not (up to about 370 ms), reverb only from a tail an exposed note-off leaves, tremolo only from one rate. gap_level_db is the level between the notes: about -15 dB dry, a few dB when a room or a delay fills them.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAnalyze(cmd, args[0], flags)
		},
	}
	cmd.Flags().StringVar(&flags.input, "input", "", "capture kind: di, amp, mic, or mix (mix skips pitch and pickup)")
	cmd.Flags().StringVar(&flags.pickup, "pickup", "", "pickup used: bridge, middle or neck")
	cmd.Flags().StringVar(&flags.channel, "channel", "", "channel to read: mix (default), left, right or side (L-R, which cancels centred bass and drums)")
	cmd.Flags().StringVar(&flags.note, "note", "", "free-form note about the sample")
	cmd.Flags().Float64Var(&flags.start, "start", 0, "skip this many seconds from the beginning")
	cmd.Flags().Float64Var(&flags.duration, "duration", 0, "analyse only this many seconds after --start (0 = to the end)")
	cmd.Flags().Float64Var(&flags.maxSeconds, "max-seconds", audio.DefaultMaxEstimatedSeconds, "refuse a sample whose estimated analysis time exceeds this many seconds")
	cmd.Flags().BoolVar(&flags.estimateOnly, "estimate-only", false, "print the runtime estimate without analysing")
	cmd.Flags().BoolVar(&flags.recipeOut, "recipe", false, "print the device-independent recipe instead of the raw profile")
	cmd.Flags().BoolVar(&flags.suggestOut, "suggest", false, "print the front-panel knobs the profile implies, with reasons, caveats and a per-device view")
	cmd.Flags().BoolVar(&flags.describeOut, "describe", false, "print the recording's shape (timeline, stops, envelope repeat lags) and delivery level without measuring a tone")
	return cmd
}

// runAnalyze answers one analyze invocation.
func runAnalyze(cmd *cobra.Command, path string, flags analyzeFlags) error {
	kind, err := audio.ParseInputKind(flags.input)
	if err != nil {
		return err
	}
	channel, err := audio.ParseChannelKind(flags.channel)
	if err != nil {
		return err
	}
	provenance := audio.Provenance{Input: kind, PickupPosition: flags.pickup, Note: flags.note}
	if flags.estimateOnly || flags.describeOut {
		return showShape(cmd, path, provenance, channel, flags)
	}
	profile, err := audio.AnalyzeFile(cmd.Context(), path, provenance, audio.FileOptions{
		Channel:             channel,
		Start:               audio.Seconds(flags.start),
		Length:              audio.Seconds(flags.duration),
		MaxEstimatedSeconds: flags.maxSeconds,
	})
	if err != nil {
		return err
	}
	if flags.recipeOut {
		return printJSON(cmd.OutOrStdout(), recipe.FromProfile(profile))
	}
	if flags.suggestOut {
		return printJSON(cmd.OutOrStdout(), voicing.Suggest(profile))
	}
	return printJSON(cmd.OutOrStdout(), profile)
}

// showShape answers --describe and --estimate-only, which read the recording
// without measuring a tone on it.
func showShape(cmd *cobra.Command, path string, provenance audio.Provenance, channel audio.ChannelKind, flags analyzeFlags) error {
	signal, err := audio.OpenAudio(path)
	if err != nil {
		return err
	}
	if signal, err = signal.Channel(channel); err != nil {
		return err
	}
	if signal, err = signal.Window(audio.Seconds(flags.start), audio.Seconds(flags.duration)); err != nil {
		return err
	}
	if flags.describeOut {
		return printJSON(cmd.OutOrStdout(), audio.Describe(signal))
	}
	return printJSON(cmd.OutOrStdout(), audio.EstimateWork(signal, provenance, audio.DefaultConfig))
}
