package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/configure"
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
		Long: "Sketch a preset in the words a player uses, or from a recipe, with no unit " +
			"involved: the neutral preset is what this produces, and a device is " +
			"something the sketch is mapped onto afterwards. Nothing asks for a unit - a " +
			"space is named and an echo is named, and the milliseconds a delay takes are " +
			"calculated from the tempo and the note value.\n\n" +
			"Inside a terminal the questions are one wizard: gum's menus when gum is " +
			"installed, the built-in one otherwise, where the arrow keys move, enter " +
			"advances, the left arrow goes back and a number picks in one press. A pipe " +
			"answers with the same numbers, and the flags answer everything, so the " +
			"pipeline runs without anyone watching.",
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return runConfigure(cmd, flags) },
	}
	cmd.Flags().StringVarP(&flags.device, "device", "d", "", "target device: "+configure.OrList(configurableDevices())+", or any model guitar-modeler-mcp device list shows")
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

// runConfigure asks where to start and what to write, drafts the preset and
// prints the report last.
func runConfigure(cmd *cobra.Command, flags configureFlags) error {
	entries, err := recipeShelf()
	if err != nil {
		return err
	}
	choices, err := askConfigureFlow(cmd, entries, flags)
	if err != nil {
		return cancellation(err)
	}
	return writeConfigured(cmd, flags, entries, choices)
}

// cancellation names a wizard that was left, rather than a broken answer.
func cancellation(err error) error {
	if errors.Is(err, configure.ErrCancelled) {
		return fmt.Errorf("nothing was written: the wizard was left before the answers were given")
	}
	return err
}

// deviceLabels are the proper names of the devices a preset can be written for.
func deviceLabels(targets []string) []string {
	labels, _ := deviceChoices(targets)
	return labels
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
