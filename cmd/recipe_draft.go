package cmd

import (
	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/recipes"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
)

// draftEntry drafts a library entry for a device, honouring the flags that
// choose a model over the catalog's answer. Both entrances - the name on the
// command line and the wizard - come through here, so they cannot drift.
func draftEntry(entry recipes.Entry, profile *audio.Profile, device string, flags recipeApplyFlags) (sketch.Result, error) {
	return recipes.Draft(entry, profile, device, sketch.Name(flags.name, entry.Name),
		sketch.Choices(flags.amp, flags.cab)...)
}

// writeDraft writes what the draft asks for and prints the report of what landed.
func writeDraft(cmd *cobra.Command, result sketch.Result, device string, flags recipeApplyFlags) error {
	_, err := writeDraftReport(cmd, result, device, flags)
	return err
}

// writeDraftReport is writeDraft with the report returned, for a caller that also
// wants to tell a person where the files went.
func writeDraftReport(cmd *cobra.Command, result sketch.Result, device string, flags recipeApplyFlags) (sketch.Written, error) {
	outDir := flags.outDir
	if outDir == "" {
		outDir = "."
	}
	written, err := sketch.Write(result, outDir, device, flags.model, flags.irOnly)
	if err != nil {
		return sketch.Written{}, err
	}
	if err := printJSON(cmd.OutOrStdout(), written); err != nil {
		return sketch.Written{}, err
	}
	return written, nil
}
