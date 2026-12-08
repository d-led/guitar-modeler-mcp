package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
)

// runRecipeWizard is `recipe apply` with nothing named: the questions come from
// the shelf and the device list, so a person picks with the arrow keys and the
// preset comes out. The flags that were given still answer their questions, so a
// half-answered command asks only for what is missing.
func runRecipeWizard(cmd *cobra.Command, flags recipeApplyFlags) error {
	entries, err := recipeShelf()
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return fmt.Errorf("the recipe library is empty, so there is nothing to offer")
	}

	speaker, done := asker()
	defer done()
	if speaker == nil {
		return fmt.Errorf("no recipe named and nobody can ask: `recipe apply <name>` or `recipe list` shows the shelf")
	}
	entry, device, err := askRecipe(speaker, entries, flags.device, cmd.Flags().Changed("device"))
	if err != nil {
		return err
	}
	if flags.model, err = askModel(speaker, device, flags.model); err != nil {
		return err
	}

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
