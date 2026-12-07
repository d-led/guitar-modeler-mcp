package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

// sketchFlags are the sketch command's inputs.
type sketchFlags struct {
	device   string
	model    string
	name     string
	outDir   string
	channel  string
	start    float64
	duration float64
	irOnly   bool
}

// sketchReport is what the command prints: the files it wrote, what the target
// could not take, and the assumptions behind the draft.
type sketchReport struct {
	Intermediate string   `json:"intermediate"`
	DeviceFile   string   `json:"device_file,omitempty"`
	Notes        []string `json:"notes,omitempty"`
	NotCarried   []string `json:"not_carried,omitempty"`
}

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
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSketch(cmd, args[0], flags)
		},
	}
	cmd.Flags().StringVarP(&flags.device, "device", "d", convert.DeviceGigboard,
		"target device: gigboard, mooer, gp200, thr, wazaair or quad-cortex")
	cmd.Flags().StringVarP(&flags.model, "model", "m", "", "device model, where the device has more than one (mooer: GE150)")
	cmd.Flags().StringVarP(&flags.name, "name", "n", "", "preset name (default: the recording's file name)")
	cmd.Flags().StringVarP(&flags.outDir, "out", "o", "", "output directory (default: the recording's own)")
	cmd.Flags().StringVar(&flags.channel, "channel", "", "channel to read: mix (default), left, right or side")
	cmd.Flags().Float64Var(&flags.start, "start", 0, "skip this many seconds from the beginning")
	cmd.Flags().Float64Var(&flags.duration, "duration", 0, "analyze only this many seconds after --start (0 = to the end)")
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
	profile, err := audio.AnalyzeFile(cmd.Context(), path, audio.Provenance{}, audio.FileOptions{
		Channel:             channel,
		Start:               audio.Seconds(flags.start),
		Length:              audio.Seconds(flags.duration),
		MaxEstimatedSeconds: audio.DefaultMaxEstimatedSeconds,
	})
	if err != nil {
		return err
	}

	name := flags.name
	if strings.TrimSpace(name) == "" {
		name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	catalogDevice, err := sketch.Device(flags.device, flags.model)
	if err != nil {
		return err
	}
	result, err := sketch.FromProfile(profile, catalogDevice, fileutil.SanitizeName(name))
	if err != nil {
		return err
	}

	outDir := flags.outDir
	if outDir == "" {
		outDir = filepath.Dir(path)
	}
	report, err := writeSketch(result, outDir, flags)
	if err != nil {
		return err
	}
	return printJSON(cmd.OutOrStdout(), report)
}

// writeSketch writes the neutral preset, then the device file when the target
// takes one, and reports what did not travel.
func writeSketch(result sketch.Result, outDir string, flags sketchFlags) (sketchReport, error) {
	irPath := filepath.Join(outDir, result.Preset.Name+".ir.json")
	if err := xchange.WriteFile(irPath, result.Preset); err != nil {
		return sketchReport{}, err
	}
	report := sketchReport{Intermediate: irPath, Notes: result.Notes}
	target := strings.ToLower(strings.TrimSpace(flags.device))
	if flags.irOnly {
		return report, nil
	}
	if target == convert.DeviceQC {
		// The Quad Cortex takes presets through Cortex Cloud, so the draft stops
		// at the neutral form, which is what a person feeds the cloud.
		return report, nil
	}
	converted, err := convert.Convert(convert.DeviceIR, target, irPath, outDir, flags.model, "")
	if err != nil {
		return sketchReport{}, fmt.Errorf("write the %s preset: %w", target, err)
	}
	report.DeviceFile = converted.Path
	report.NotCarried = converted.Lost
	return report, nil
}
