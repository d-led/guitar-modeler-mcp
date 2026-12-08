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

// runRecipeWizard is `recipe apply` with nothing named: the questions come from
// the shelf and the device list, so a person picks with the arrow keys, steps back
// to change an answer, and the preset comes out last.
func runRecipeWizard(cmd *cobra.Command, flags recipeApplyFlags) error {
	entries, err := recipeShelf()
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return fmt.Errorf("the recipe library is empty, so there is nothing to offer")
	}
	answers, err := askRecipeAnswers(entries, flags)
	if err != nil {
		return cancellation(err)
	}
	entry, device, model, err := recipeResult(entries, flags, answers)
	if err != nil {
		return err
	}
	flags.model = model

	profile, err := profileFrom(cmd, flags.from, flags.channel)
	if err != nil {
		return err
	}
	catalogDevice, err := sketch.Device(device, flags.model)
	if err != nil {
		return err
	}
	result, err := draftEntry(entry, profile, catalogDevice, flags)
	if err != nil {
		return err
	}
	return writeDraft(cmd, result, device, flags)
}

// askRecipeAnswers asks the recipe questions in one wizard on the terminal, drawn
// on stderr so the report is the last thing on stdout. A pipe gets an error rather
// than a silent half-answer: naming the recipe is what a script does.
func askRecipeAnswers(entries []recipes.Entry, flags recipeApplyFlags) (map[string]string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return nil, fmt.Errorf("no recipe named and no terminal to ask in: `recipe apply <name>` picks one by name, `recipe list` shows the shelf")
	}
	return configure.AskWizard(os.Stdin, os.Stderr, recipeFlow(entries, flags))
}
