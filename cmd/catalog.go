package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/assets"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/params"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
)

func newCatalogCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "catalog",
		Short: "List the models available on the device",
	}

	fxCmd := &cobra.Command{
		Use:   "fx",
		Args:  noArgs,
		Short: "List effect modules",
		RunE:  runListFX,
	}
	fxCmd.Flags().String("category", "", "only list effects in this category (see `catalog fx-categories`)")
	fxCmd.Flags().String("query", "", "filter effects by name, category, description or capability (e.g. \"pitch shift\")")

	cmd.AddCommand(
		&cobra.Command{
			Use:   "amps [query]",
			Short: "List amp models",
			Args:  cobra.ArbitraryArgs,
			RunE:  runListAmps,
		},
		&cobra.Command{
			Use:   "cabs [query]",
			Short: "List cabinet models",
			Args:  cobra.ArbitraryArgs,
			RunE:  runListCabs,
		},
		&cobra.Command{
			Use:   "mics [query]",
			Short: "List microphone models",
			Args:  cobra.ArbitraryArgs,
			RunE:  runListMics,
		},
		fxCmd,
		&cobra.Command{
			Use:   "fx-categories",
			Args:  noArgs,
			Short: "List effect categories with module counts",
			RunE:  runListFXCategories,
		},
		&cobra.Command{
			Use:   "variants <module>",
			Short: "List the other models in the same family as an effect",
			Args:  cobra.ExactArgs(1),
			RunE:  runListVariants,
		},
		&cobra.Command{
			Use:   "presets <module>",
			Short: "List factory presets for an effect module",
			Args:  cobra.ExactArgs(1),
			RunE:  runListPresets,
		},
		&cobra.Command{
			Use:   "params <module>",
			Short: "Describe a module's parameters: kinds, ranges, units and options",
			Args:  cobra.ExactArgs(1),
			RunE:  runListParams,
		},
	)
	return cmd
}

func runListFX(cmd *cobra.Command, _ []string) error {
	a, err := newApp(cmd.OutOrStdout())
	if err != nil {
		return err
	}
	category, _ := cmd.Flags().GetString("category")
	if category != "" {
		return a.printJSON(params.FXListingsByCategory(a.cat, category))
	}
	query, _ := cmd.Flags().GetString("query")
	if query != "" {
		list := params.FXListingsMatching(a.cat, query)
		if err := a.printJSON(list); err != nil {
			return err
		}
		hintWrongCatalog(cmd, query, len(list))
		return nil
	}
	return a.printJSON(params.FXListings(a.cat))
}

func runListAmps(cmd *cobra.Command, args []string) error {
	a, err := newApp(cmd.OutOrStdout())
	if err != nil {
		return err
	}
	list := params.AmpListings(a.cat, queryWords(args))
	if err := a.printJSON(list); err != nil {
		return err
	}
	hintWrongCatalog(cmd, queryWords(args), len(list))
	return nil
}

func runListCabs(cmd *cobra.Command, args []string) error {
	a, err := newApp(cmd.OutOrStdout())
	if err != nil {
		return err
	}
	list := a.cat.CabsMatching(queryWords(args))
	if err := a.printJSON(list); err != nil {
		return err
	}
	hintWrongCatalog(cmd, queryWords(args), len(list))
	return nil
}

func runListMics(cmd *cobra.Command, args []string) error {
	a, err := newApp(cmd.OutOrStdout())
	if err != nil {
		return err
	}
	list := a.cat.MicsMatching(queryWords(args))
	if err := a.printJSON(list); err != nil {
		return err
	}
	hintWrongCatalog(cmd, queryWords(args), len(list))
	return nil
}

// hintWrongCatalog names the remedy when a catalog query found nothing and the
// word is a device this tool knows: `catalog` lists the HeadRush Gigboard's own
// tables, so a device id is the wrong thing to look for here, and the empty list
// would otherwise read as "this model does not exist". A misspelt model keeps the
// empty answer, because that is the answer then.
func hintWrongCatalog(cmd *cobra.Command, query string, found int) {
	if found > 0 || strings.TrimSpace(query) == "" {
		return
	}
	if _, _, known := devices.Family(query); known {
		id := devices.ID(query)
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(),
			"nothing in the Gigboard catalog matches %q, because that is a device: catalog lists the HeadRush Gigboard's own tables, and `guitar-modeler-mcp models %s` lists %s's models\n",
			query, id, devices.Describe(id))
		return
	}
	if device, model := ingredients.Finding(query); model != "" {
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(),
			"nothing in the Gigboard catalog matches %q: %q is a %s model, and `guitar-modeler-mcp models %s` lists them\n",
			query, model, devices.Describe(device), device)
	}
}

func runListFXCategories(cmd *cobra.Command, _ []string) error {
	a, err := newApp(cmd.OutOrStdout())
	if err != nil {
		return err
	}
	return a.printJSON(params.FXCategories(a.cat))
}

func runListVariants(cmd *cobra.Command, args []string) error {
	a, err := newApp(cmd.OutOrStdout())
	if err != nil {
		return err
	}
	f, ok := a.cat.FXByName(args[0])
	if !ok {
		return fmt.Errorf("unknown effect type %q", args[0])
	}
	out := make([]params.FXListing, 0)
	for _, v := range params.FXListingsByFamily(a.cat, f.Family) {
		if !strings.EqualFold(v.Name, f.Name) {
			out = append(out, v)
		}
	}
	return a.printJSON(out)
}

func runListPresets(cmd *cobra.Command, args []string) error {
	a, err := newApp(cmd.OutOrStdout())
	if err != nil {
		return err
	}
	name := args[0]
	if f, ok := a.cat.FXByName(name); ok {
		name = f.Name
	}
	presets, err := assets.Presets(strings.ToUpper(name))
	if err != nil {
		return fmt.Errorf("no presets for module %q: %w", name, err)
	}
	return a.printJSON(presets)
}

func runListParams(cmd *cobra.Command, args []string) error {
	a, err := newApp(cmd.OutOrStdout())
	if err != nil {
		return err
	}
	spec, err := params.Describe(a.cat, args[0])
	if err != nil {
		return err
	}
	return a.printJSON(spec)
}

// queryWords is what a person typed as one query: a model name, a piece of
// hardware or an idea is two words as often as one ("foxy 30", "Fender
// Bassman"), so the words are joined instead of the last one being refused.
func queryWords(args []string) string { return strings.Join(args, " ") }

// printJSON writes v as indented JSON, the shape every listing and analysis
// command answers in.
func printJSON(w io.Writer, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(b))
	return err
}

// printJSON writes v to the command's output.
func (a *app) printJSON(v any) error { return printJSON(a.out, v) }
