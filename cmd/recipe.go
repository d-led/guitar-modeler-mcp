package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/recipes"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

func newRecipeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recipe",
		Short: "Browse the recipe library and apply one to a device",
		Long: "The library holds starting points written down rather than read off a device: a " +
			"gain class, the ingredients a tone is built from and the numbers between them, each " +
			"with a note on where its numbers come from. Applying one drafts the preset through " +
			"the same path a recording takes, so the device's own models and limits apply.",
	}
	cmd.AddCommand(newRecipeListCmd(), newRecipeShowCmd(), newRecipeApplyCmd())
	return cmd
}

func newRecipeListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list [words...]",
		Short: "List the recipes matching every word given",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := recipes.Load()
			if err != nil {
				return err
			}
			return printJSON(cmd.OutOrStdout(), recipes.Find(entries, args))
		},
	}
}

func newRecipeShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <name>",
		Short: "Show one recipe in full",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := recipes.Load()
			if err != nil {
				return err
			}
			entry, ok := recipes.Get(entries, args[0])
			if !ok {
				return fmt.Errorf("no recipe named %q; recipe list shows the shelf", args[0])
			}
			return printJSON(cmd.OutOrStdout(), entry)
		},
	}
}

// recipeApplyFlags are the apply command's inputs.
type recipeApplyFlags struct {
	device  string
	model   string
	name    string
	outDir  string
	from    string
	channel string
	irOnly  bool
}

func newRecipeApplyCmd() *cobra.Command {
	var flags recipeApplyFlags
	cmd := &cobra.Command{
		Use:   "apply <name>",
		Short: "Draft a preset from a recipe, and write it for a device",
		Long: "Draft the named recipe for a device and write the neutral preset and, where the " +
			"device takes one, its own preset file. With --from, a recording also sets the " +
			"front-panel knobs, so the recipe's chain and the take's tone meet.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRecipeApply(cmd, args[0], flags)
		},
	}
	cmd.Flags().StringVarP(&flags.device, "device", "d", convert.DeviceGigboard,
		"target device: gigboard, mooer, gp200, thr, wazaair or quad-cortex")
	cmd.Flags().StringVarP(&flags.model, "model", "m", "", "device model, where the device has more than one (mooer: GE150)")
	cmd.Flags().StringVarP(&flags.name, "name", "n", "", "preset name (default: the recipe's name)")
	cmd.Flags().StringVarP(&flags.outDir, "out", "o", "", "output directory (default: the current directory)")
	cmd.Flags().StringVar(&flags.from, "from", "", "recording to take the front-panel knobs from")
	cmd.Flags().StringVar(&flags.channel, "channel", "", "channel to read when --from is given: mix (default), left, right or side")
	cmd.Flags().BoolVar(&flags.irOnly, "ir-only", false, "write only the neutral preset, no device file")
	return cmd
}

// runRecipeApply resolves the entry, reads the optional recording, drafts and
// writes.
func runRecipeApply(cmd *cobra.Command, name string, flags recipeApplyFlags) error {
	entries, err := recipes.Load()
	if err != nil {
		return err
	}
	entry, ok := recipes.Get(entries, name)
	if !ok {
		return fmt.Errorf("no recipe named %q; recipe list shows the shelf", name)
	}
	profile, err := profileFrom(cmd, flags.from, flags.channel)
	if err != nil {
		return err
	}
	catalogDevice, err := sketch.Device(flags.device, flags.model)
	if err != nil {
		return err
	}
	result, err := recipes.Draft(entry, profile, catalogDevice, sketch.Name(flags.name, entry.Name))
	if err != nil {
		return err
	}
	outDir := flags.outDir
	if outDir == "" {
		outDir = "."
	}
	written, err := sketch.Write(result, outDir, flags.device, flags.model, flags.irOnly)
	if err != nil {
		return err
	}
	return printJSON(cmd.OutOrStdout(), written)
}

// profileFrom analyses an optional recording; nil means the recipe alone decides.
func profileFrom(cmd *cobra.Command, path, channelName string) (*audio.Profile, error) {
	if strings.TrimSpace(path) == "" {
		return nil, nil
	}
	channel, err := audio.ParseChannelKind(channelName)
	if err != nil {
		return nil, err
	}
	profile, err := audio.AnalyzeFile(cmd.Context(), path, audio.Provenance{}, audio.FileOptions{
		Channel:             channel,
		MaxEstimatedSeconds: audio.DefaultMaxEstimatedSeconds,
	})
	if err != nil {
		return nil, err
	}
	return &profile, nil
}
