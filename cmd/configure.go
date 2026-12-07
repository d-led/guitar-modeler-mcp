package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/configure"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

// configurableDevices are the targets a configured preset can be written for.
func configurableDevices() []string {
	return []string{convert.DeviceGigboard, convert.DeviceMooer, convert.DeviceGP200,
		convert.DeviceTHR, convert.DeviceWaza, convert.DeviceQC}
}

// configureFlags are the configurator's answers, given ahead of time.
type configureFlags struct {
	device     string
	model      string
	instrument string
	gain       string
	room       string
	echo       string
	division   string
	tempoBPM   float64
	name       string
	outDir     string
	amp        string
	cab        string
	irOnly     bool
}

func newConfigureCmd() *cobra.Command {
	var flags configureFlags
	cmd := &cobra.Command{
		Use:   "configure",
		Short: "Build a preset from words: a gain character, a space, an echo",
		Long: "Answer a few questions in the words a player uses and get a preset out. Nothing " +
			"asks for a unit: a space is named and an echo is named, and the milliseconds a " +
			"delay takes are calculated from the tempo and the note value. Inside a terminal " +
			"the questions are menus and a text box; in a script the flags answer them, so the " +
			"same pipeline runs without anyone watching.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return runConfigure(cmd, flags) },
	}
	cmd.Flags().StringVarP(&flags.device, "device", "d", "", "target device: "+configure.OrList(configurableDevices()))
	cmd.Flags().StringVarP(&flags.model, "model", "m", "", "device model, where the device has more than one (mooer: GE150)")
	cmd.Flags().StringVar(&flags.instrument, "instrument", "", "instrument: "+configure.OrList(configure.Instruments()))
	cmd.Flags().StringVarP(&flags.gain, "gain", "g", "", "gain character: "+configure.OrList(configure.Gains()))
	cmd.Flags().StringVar(&flags.room, "room", "", "space: no room, small room, plate, hall or big hall")
	cmd.Flags().StringVar(&flags.echo, "echo", "", "echo: no echo, slapback, in tempo or wash")
	cmd.Flags().StringVar(&flags.division, "division", "", "note value for an echo in tempo: quarter note, dotted eighth, eighth note, eighth triplet or sixteenth note")
	cmd.Flags().Float64Var(&flags.tempoBPM, "bpm", 0, "the song's tempo in beats per minute: an echo in tempo is measured against it, and a device with a tempo field stores it")
	cmd.Flags().StringVarP(&flags.name, "name", "n", "", "preset name (default: the gain and the space)")
	cmd.Flags().StringVarP(&flags.outDir, "out", "o", "", "output directory (default: the current directory)")
	cmd.Flags().StringVar(&flags.amp, "amp", "", "amp model to use instead of the one the gain class picks")
	cmd.Flags().StringVar(&flags.cab, "cab", "", "cabinet model to use instead of the catalog's first")
	cmd.Flags().BoolVar(&flags.irOnly, "ir-only", false, "write only the neutral preset, no device file")
	return cmd
}

// runConfigure asks for whatever the flags left open, builds the recipe, drafts
// it for the device and writes it.
func runConfigure(cmd *cobra.Command, flags configureFlags) error {
	speaker := asker()
	answers, err := configure.Ask(speaker, configurableDevices(), flags.answers())
	if err != nil {
		return err
	}
	rec, err := configure.Build(answers)
	if err != nil {
		if speaker == nil {
			return fmt.Errorf("%w\ngum is not installed, so nothing can ask the questions: `brew install gum` gives you menus, or pass every answer as a flag", err)
		}
		return err
	}
	device, err := sketch.Device(answers.Device, flags.model)
	if err != nil {
		return err
	}
	drafted, err := sketch.FromRecipe(rec, nil, device, sketch.Name(answers.Name, configure.Name(answers)),
		sketch.Choices(flags.amp, flags.cab)...)
	if err != nil {
		return err
	}
	outDir := flags.outDir
	if outDir == "" {
		outDir = "."
	}
	written, err := sketch.Write(drafted, outDir, answers.Device, flags.model, flags.irOnly)
	if err != nil {
		return err
	}
	return printJSON(cmd.OutOrStdout(), written)
}

// asker is the terminal, when there is one that can ask. Without gum the flags
// have to carry every answer, and the errors say which one is missing.
func asker() configure.Asker {
	if configure.Available() {
		return configure.Gum{}
	}
	return nil
}

// answers reads the flags as the answers they are.
func (f configureFlags) answers() configure.Answers {
	return configure.Answers{
		Device:     f.device,
		Instrument: f.instrument,
		Gain:       f.gain,
		Room:       f.room,
		Echo:       f.echo,
		Division:   f.division,
		TempoBPM:   f.tempoBPM,
		Name:       f.name,
	}
}
