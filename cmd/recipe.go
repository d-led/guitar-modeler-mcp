package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	"github.com/d-led/guitar-modeler-mcp/internal/recipes"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

// recipeLibraries are the library files the commands search beside the shipped
// shelf, so a person's own harvested tones are as askable as ours.
var recipeLibraries []string

func newRecipeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recipe",
		Short: "Browse the recipe library, apply one, or harvest one from a preset",
		Long: "The library holds starting points written down rather than read off a device: a " +
			"gain class, the ingredients a tone is built from and the numbers between them, each " +
			"with a note on where its numbers come from. Applying one drafts the preset through " +
			"the same path a recording takes, so the device's own models and limits apply. " +
			"Harvesting reads a preset you already play and writes it down as an entry, so the " +
			"library grows from your own tones.",
	}
	cmd.PersistentFlags().StringArrayVarP(&recipeLibraries, "library", "l", nil,
		"additional library file to search and apply from (repeatable)")
	cmd.AddCommand(newRecipeListCmd(), newRecipeSearchCmd(), newRecipeShowCmd(), newRecipeApplyCmd(), newRecipeHarvestCmd())
	return cmd
}

// recipeShelf is the shipped library plus any files named with --library.
func recipeShelf() ([]recipes.Entry, error) { return recipes.Shelf(recipeLibraries) }

func newRecipeListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list [words...]",
		Short: "List the recipes matching every word given",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := recipeShelf()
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
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := recipeShelf()
			if err != nil {
				return err
			}
			entry, ok := recipes.Get(entries, strings.Join(args, " "))
			if !ok {
				return noSuchRecipe(strings.Join(args, " "))
			}
			return printJSON(cmd.OutOrStdout(), entry)
		},
	}
}

// noSuchRecipe names the miss and both ways to find the recipe: a name that is
// two words is easy to type unquoted, and a word nobody wrote down is an idea the
// shelf has never had rather than a typo.
func noSuchRecipe(name string) error {
	return fmt.Errorf("no recipe named %q: `recipe apply <name>` takes a name with spaces as it is, "+
		"`recipe search <words>` finds one by an idea, and `recipe list` shows the shelf", name)
}

// newRecipeSearchCmd answers an idea rather than narrowing a listing: the words a
// person types when they do not know what the shelf calls the thing, ranked so the
// name they half remember comes before a note that mentions it in passing.
func newRecipeSearchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search [words...]",
		Short: "Find a recipe by an idea, best match first",
		Long: "The words a person types when they do not know what the shelf calls it: what the " +
			"effect does (\"ping pong\", \"slapback\"), the sound they have in mind, the name they " +
			"half remember. The best match comes first and says which of the words it answered; a " +
			"word no recipe knows is named, so an idea the shelf has never had is said rather than " +
			"answered with an empty list.",
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := recipeShelf()
			if err != nil {
				return err
			}
			found := recipes.Search(entries, args)
			if err := printJSON(cmd.OutOrStdout(), found); err != nil {
				return err
			}
			hintWordsTheShelfDoesNotKnow(cmd, found, len(entries))
			return nil
		},
	}
}

// hintWordsTheShelfDoesNotKnow says, on the error stream so the JSON stays a JSON
// document, which words no recipe answered and how to grow the shelf.
func hintWordsTheShelfDoesNotKnow(cmd *cobra.Command, found recipes.Found, shelfSize int) {
	if len(found.Missed) == 0 {
		return
	}
	_, _ = fmt.Fprintf(cmd.ErrOrStderr(),
		"no recipe says %s; the shelf holds %d, and `guitar-modeler-mcp recipe list` shows them. "+
			"A word nobody has written down yet is a recipe to add: see docs/recipes.md\n",
		strings.Join(quoteAll(found.Missed), ", "), shelfSize)
}

// quoteAll puts each word in the quotes a sentence reads it in.
func quoteAll(words []string) []string {
	out := make([]string, 0, len(words))
	for _, word := range words {
		out = append(out, fmt.Sprintf("%q", word))
	}
	return out
}

// recipeApplyFlags are the apply command's inputs.
type recipeApplyFlags struct {
	device  string
	model   string
	name    string
	outDir  string
	from    string
	channel string
	amp     string
	cab     string
	irOnly  bool
}

func newRecipeApplyCmd() *cobra.Command {
	var flags recipeApplyFlags
	cmd := &cobra.Command{
		Use:   "apply <name>",
		Short: "Draft a preset from a recipe, and write it for a device",
		Long: "Draft the named recipe for a device and write the neutral preset and, where the " +
			"device takes one, its own preset file. With --from, a recording also sets the " +
			"front-panel knobs, so the recipe's chain and the take's tone meet. With no name, a " +
			"wizard offers the shelf: pick a recipe, pick the device, keep or drop each effect.",
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return runRecipeWizard(cmd, flags)
			}
			return runRecipeApply(cmd, strings.Join(args, " "), flags)
		},
	}
	cmd.Flags().StringVarP(&flags.device, "device", "d", convert.DeviceGigboard,
		"target device: gigboard, mooer, gp200, thr, wazaair, nux, nux-mk2 or quad-cortex, or any model guitar-modeler-mcp device list shows")
	cmd.Flags().StringVarP(&flags.model, "model", "m", "", "device model, where the device has more than one (mooer: GE150)")
	cmd.Flags().StringVarP(&flags.name, "name", "n", "", "preset name (default: the recipe's name)")
	cmd.Flags().StringVarP(&flags.outDir, "out", "o", "", "output directory (default: the current directory)")
	cmd.Flags().StringVar(&flags.from, "from", "", "recording to take the front-panel knobs from")
	cmd.Flags().StringVar(&flags.channel, "channel", "", "channel to read when --from is given: mix (default), left, right or side")
	cmd.Flags().StringVar(&flags.amp, "amp", "", "amp model to use instead of the one the gain class picks")
	cmd.Flags().StringVar(&flags.cab, "cab", "", "cabinet model to use instead of the one the draft picks")
	cmd.Flags().BoolVar(&flags.irOnly, "ir-only", false, "write only the neutral preset, no device file")
	return cmd
}

// runRecipeApply resolves the entry, reads the optional recording, drafts and
// writes.
func runRecipeApply(cmd *cobra.Command, name string, flags recipeApplyFlags) error {
	entries, err := recipeShelf()
	if err != nil {
		return err
	}
	entry, ok := recipes.Get(entries, name)
	if !ok {
		return noSuchRecipe(name)
	}
	profile, err := profileFrom(cmd, flags.from, flags.channel)
	if err != nil {
		return err
	}
	catalogDevice, err := sketch.Device(flags.device, flags.model)
	if err != nil {
		return err
	}
	result, err := draftEntry(entry, profile, catalogDevice, flags)
	if err != nil {
		return err
	}
	return writeDraft(cmd, result, flags.device, flags)
}

// recipeHarvestFlags are the harvest command's inputs.
type recipeHarvestFlags struct {
	device  string
	catalog string
	serial  string
	name    string
	tags    []string
	out     string
}

func newRecipeHarvestCmd() *cobra.Command {
	var flags recipeHarvestFlags
	cmd := &cobra.Command{
		Use:   "harvest <preset>",
		Short: "Write a preset you already play down as a library entry",
		Long: "Read a preset in any format this tool decodes and write it down as a recipe: the " +
			"gain class the amp states, the effects from the blocks it plays, and every value the " +
			"preset stores in the units the recipe speaks. Each block keeps the model it came from " +
			"and the hardware that model stands for, so another device can be offered the same " +
			"hardware. Without --out the entry is printed, so you can look before you keep it.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRecipeHarvest(cmd, args[0], flags)
		},
	}
	cmd.Flags().StringVarP(&flags.device, "device", "d", "",
		"source device, when the file's extension does not say it: "+strings.Join(convert.Sources(), ", "))
	cmd.Flags().StringVar(&flags.catalog, "catalog", "",
		"device catalog to place the models against, when the file is a neutral preset rather than a device's own")
	cmd.Flags().StringVar(&flags.serial, "serial", "", "the Quad Cortex unit's serial, which its .pb files need")
	cmd.Flags().StringVarP(&flags.name, "name", "n", "", "name for the entry (default: the preset's own name)")
	cmd.Flags().StringArrayVar(&flags.tags, "tag", nil, "tags to add beyond the gain class and the effects (repeatable)")
	cmd.Flags().StringVarP(&flags.out, "out", "o", "", "library file to add the entry to (created if absent)")
	return cmd
}

// runRecipeHarvest reads the preset, harvests the recipe, and either prints it or
// adds it to a library file.
func runRecipeHarvest(cmd *cobra.Command, path string, flags recipeHarvestFlags) error {
	source := flags.device
	if source == "" {
		source = convert.SourceDevice(path)
	}
	preset, err := convert.Read(source, path, flags.serial)
	if err != nil {
		return err
	}
	name := flags.name
	if strings.TrimSpace(name) == "" {
		name = preset.Name
	}
	catalog, err := harvestCatalog(source, flags.catalog, path)
	if err != nil {
		return err
	}
	entry, err := recipes.Harvest(preset, catalog, name)
	if err != nil {
		return err
	}
	entry.Tags = append(entry.Tags, flags.tags...)
	if flags.out == "" {
		return printJSON(cmd.OutOrStdout(), entry)
	}
	if err := checkLibraryPath(flags.out); err != nil {
		return err
	}
	if err := recipes.AddToFile(flags.out, entry); err != nil {
		return err
	}
	return printJSON(cmd.OutOrStdout(), harvested{Library: flags.out, Entry: entry})
}

// checkLibraryPath refuses a directory where a library file belongs: out names a
// file for harvest, unlike every command whose out is a directory, so the mistake
// is worth naming rather than reading as "is a directory".
func checkLibraryPath(path string) error {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return nil
	}
	return fmt.Errorf("out names the library file to add the entry to, and %s is a directory", path)
}

// harvestCatalog is the catalog a harvest places the models against: the device
// the file came off, unless the file is neutral, in which case the caller says.
func harvestCatalog(source, named, path string) (string, error) {
	if strings.TrimSpace(named) != "" {
		return named, nil
	}
	if source == convert.DeviceIR {
		return "", fmt.Errorf("a neutral preset does not name a device: --catalog takes the one whose models it holds, for example gigboard")
	}
	return ingredients.CatalogOf(source, path)
}

// harvested is what harvest prints when it wrote the entry to a library.
type harvested struct {
	Library string        `json:"library"`
	Entry   recipes.Entry `json:"entry"`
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
