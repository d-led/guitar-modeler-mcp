package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/d-led/guitar-modeler-mcp/internal/configure"
	"github.com/d-led/guitar-modeler-mcp/internal/recipes"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
)

// The wizard's question keys for the configure entrance.
const (
	headerStart   = "starting point"
	headerOutput  = "map the sketch onto a device"
	wordsChoice   = "describe it in words"
	neutralChoice = "no device: keep the sketch neutral"
)

// configureFlow is everything `configure` asks, as one page a person can move
// around: where to start - a recipe from the shelf, or the gain character, space
// and echo said in words - the questions that start needs, and, last, whether to
// map the sketch onto a device. The sketch is the product; the device is a place
// to put it.
func configureFlow(entries []recipes.Entry, given configure.Answers, deviceGiven bool) configure.Flow {
	labels, _ := entryLabels(entries)
	starts := append([]string{wordsChoice}, labels...)
	return func(answers map[string]string) []configure.Step {
		if answers[headerStart] == "" {
			return []configure.Step{{Header: headerStart, Options: starts}}
		}
		steps := startSteps(entries, labels, answers, given)
		if !deviceGiven && answers[headerOutput] == "" {
			steps = append(steps, configure.Step{Header: headerOutput, Options: outputChoices()})
		}
		return steps
	}
}

// startSteps are the questions the chosen starting point needs. A recipe brings
// its own gain, space and echo, so only its effects are asked about; words need
// the questions the configurator has always asked.
func startSteps(entries []recipes.Entry, labels []string, answers map[string]string, given configure.Answers) []configure.Step {
	if answers[headerStart] == wordsChoice {
		return configure.StepsWithoutDevice(given, answers)
	}
	return effectSteps(entries, labels, answers[headerStart])
}

// outputChoices are the ways a sketch can come out: the neutral preset on its own,
// or mapped onto one device, named the way the unit is named.
func outputChoices() []string {
	return append([]string{neutralChoice}, deviceLabels(configurableDevices())...)
}

// askConfigureFlow runs the wizard when there is a terminal, and leaves the flags
// to answer everything when there is not.
func askConfigureFlow(cmd *cobra.Command, entries []recipes.Entry, flags configureFlags) (map[string]string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return map[string]string{}, nil
	}
	deviceGiven := cmd.Flags().Changed("device") || cmd.Flags().Changed("ir-only")
	return configure.AskWizard(os.Stdin, os.Stderr, configureFlow(entries, flags.answers(), deviceGiven))
}

// writeConfigured turns what the wizard collected into a written preset: the
// recipe that was picked or the words that were given, and the output that was
// chosen.
func writeConfigured(cmd *cobra.Command, flags configureFlags, entries []recipes.Entry, choices map[string]string) error {
	device, irOnly, err := chosenOutput(flags, choices)
	if err != nil {
		return err
	}
	drafted, err := draftChosen(flags, entries, choices, device)
	if err != nil {
		return err
	}
	return writeDraft(cmd, drafted, device, recipeApplyFlags{
		model: flags.model, outDir: flags.outDir, irOnly: irOnly, name: flags.name,
	})
}

// chosenOutput is the device the draft is written for, and whether only the
// neutral preset is wanted. A neutral-only answer still drafts against a catalog,
// which is the flag's device: the models have to come from somewhere.
func chosenOutput(flags configureFlags, choices map[string]string) (string, bool, error) {
	if flags.irOnly || choices[headerOutput] == neutralChoice {
		return flags.device, true, nil
	}
	if picked := choices[headerOutput]; picked != "" {
		return deviceID(picked), false, nil
	}
	if flags.device == "" {
		return "", false, fmt.Errorf("no output chosen: pass --device, or answer the output question")
	}
	return flags.device, false, nil
}

// draftChosen is the draft the answers describe: the recipe that was picked with
// the effects that were kept, or the recipe the words build.
func draftChosen(flags configureFlags, entries []recipes.Entry, choices map[string]string, device string) (sketch.Result, error) {
	if start := choices[headerStart]; start != "" && start != wordsChoice {
		labels, _ := entryLabels(entries)
		entry, ok := chosenEntry(entries, labels, start)
		if !ok {
			return sketch.Result{}, fmt.Errorf("no recipe named %q; recipe list shows the shelf", start)
		}
		return draftEntry(keepEffects(entry, choices), nil, device, recipeApplyFlags{
			model: flags.model, outDir: flags.outDir, name: flags.name, amp: flags.amp, cab: flags.cab,
		})
	}
	return draftFromWords(flags, choices, device)
}

// draftFromWords is the configurator's own path: the words become a recipe.
func draftFromWords(flags configureFlags, choices map[string]string, device string) (sketch.Result, error) {
	answers, err := configure.ApplyAnswers(flags.answers(), choices)
	if err != nil {
		return sketch.Result{}, err
	}
	answers.Device = device
	rec, err := configure.Build(answers)
	if err != nil {
		return sketch.Result{}, fmt.Errorf("%w\nnothing can ask the questions here, so the answers have to be flags: `gmm configure --device gigboard --gain crunch --room hall --echo 'in tempo'`", err)
	}
	catalogDevice, err := sketch.Device(device, flags.model)
	if err != nil {
		return sketch.Result{}, err
	}
	return sketch.FromRecipe(rec, nil, catalogDevice, sketch.Name(flags.name, configure.Name(answers)),
		sketch.Choices(flags.amp, flags.cab)...)
}
