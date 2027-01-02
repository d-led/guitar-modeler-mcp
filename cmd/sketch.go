package cmd

import (
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

// sketchFlags are the sketch command's inputs.
type sketchFlags struct {
	device   string
	model    string
	name     string
	outDir   string
	channel  string
	input    string
	pickup   string
	start    float64
	duration float64
	amp      string
	cab      string
	irOnly   bool
}

// sketchReport is what the command prints: the files it wrote, what the target
// could not take, and the assumptions behind the draft.
type sketchReport = sketch.Written

func newSketchCmd() *cobra.Command {
	var flags sketchFlags
	cmd := &cobra.Command{
		Use:   "sketch <file.wav>",
		Short: "Draft a preset for a device from a recording alone",
		Long: "Analyze a short recording of one instrument and draft a preset from it: the " +
			"ingredients the sound implies choose the device's models, the measured numbers set " +
			"the effect knobs, and the device's own checked panel sets the amp. No other preset " +
			"is involved, so the result is a first draft rather than a copy.\n\n" +
			"The draft is written as a neutral preset (<name>.ir.json) and, for a device this " +
			"tool can write, as that device's preset file too. Everything the recording could " +
			"not decide is printed as a note: a cab nobody measured, a catalog that does not " +
			"tag its amps by gain, a knob the device lacks.\n\n" +
			"Expected audio: the same as analyze - 5-30 s of one instrument, DI or close-mic, " +
			"with no backing track.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				return runSketch(cmd, args[0], flags)
			}
			path, err := askTake()
			if err != nil {
				return err
			}
			return runSketch(cmd, path, flags)
		},
	}
	cmd.Flags().StringVarP(&flags.device, "device", "d", convert.DeviceGigboard,
		"target device: gigboard, mooer, gp200, thr, wazaair, nux, nux-mk2 or quad-cortex, or any model guitar-modeler-mcp device list shows")
	cmd.Flags().StringVarP(&flags.model, "model", "m", "", "device model, where the device has more than one (mooer: GE150)")
	cmd.Flags().StringVarP(&flags.name, "name", "n", "", "preset name (default: the recording's file name)")
	cmd.Flags().StringVarP(&flags.outDir, "out", "o", "", "output directory (default: the recording's own)")
	cmd.Flags().StringVar(&flags.channel, "channel", "", "channel to read: mix (default), left, right or side")
	cmd.Flags().StringVar(&flags.input, "input", "", "capture kind: di, amp, mic or mix (an amp or mic take is classed by its crest factor)")
	cmd.Flags().StringVar(&flags.pickup, "pickup", "", "pickup the recording used: bridge, middle or neck")
	cmd.Flags().Float64Var(&flags.start, "start", 0, "skip this many seconds from the beginning")
	cmd.Flags().Float64Var(&flags.duration, "duration", 0, "analyze only this many seconds after --start (0 = to the end)")
	cmd.Flags().StringVar(&flags.amp, "amp", "", "amp model to use instead of the one the gain class picks")
	cmd.Flags().StringVar(&flags.cab, "cab", "", "cabinet model to use instead of the one the draft picks")
	cmd.Flags().BoolVar(&flags.irOnly, "ir-only", false, "write only the neutral preset, no device file")
	return cmd
}

// runSketch answers one sketch invocation: read the recording, draft the
// preset, write it, and then let the converter plan it onto the device.
func runSketch(cmd *cobra.Command, path string, flags sketchFlags) error {
	channel, err := audio.ParseChannelKind(flags.channel)
	if err != nil {
		return err
	}
	kind, err := audio.ParseInputKind(flags.input)
	if err != nil {
		return err
	}
	profile, err := audio.AnalyzeFile(cmd.Context(), path,
		audio.Provenance{Input: kind, PickupPosition: flags.pickup}, audio.FileOptions{
			Channel:             channel,
			Start:               audio.Seconds(flags.start),
			Length:              audio.Seconds(flags.duration),
			MaxEstimatedSeconds: audio.DefaultMaxEstimatedSeconds,
		})
	if err != nil {
		return err
	}

	catalogDevice, err := sketch.Device(flags.device, flags.model)
	if err != nil {
		return err
	}
	result, err := sketch.FromProfile(profile, catalogDevice, sketch.Name(flags.name, path),
		sketch.Choices(flags.amp, flags.cab)...)
	if err != nil {
		return err
	}

	outDir := flags.outDir
	if outDir == "" {
		outDir = filepath.Dir(path)
	}
	written, err := sketch.Write(result, outDir, flags.device, flags.model, flags.irOnly)
	if err != nil {
		return err
	}
	return printJSON(cmd.OutOrStdout(), written)
}
