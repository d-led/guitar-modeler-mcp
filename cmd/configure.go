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
		convert.DeviceTHR, convert.DeviceWaza, convert.DeviceNUX, convert.DeviceQC}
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
	addConfigureFlags(cmd, &flags)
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
