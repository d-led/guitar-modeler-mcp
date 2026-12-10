package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/assets"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/params"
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
			Args:  cobra.MaximumNArgs(1),
			RunE:  runListAmps,
		},
		&cobra.Command{
			Use:   "cabs [query]",
			Short: "List cabinet models",
			Args:  cobra.MaximumNArgs(1),
			RunE:  runListCabs,
		},
		&cobra.Command{
			Use:   "mics [query]",
			Short: "List microphone models",
			Args:  cobra.MaximumNArgs(1),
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
		return a.printJSON(params.FXListingsMatching(a.cat, query))
	}
	return a.printJSON(params.FXListings(a.cat))
}

func runListAmps(cmd *cobra.Command, args []string) error {
	a, err := newApp(cmd.OutOrStdout())
	if err != nil {
		return err
	}
	return a.printJSON(params.AmpListings(a.cat, firstArg(args)))
}

func runListCabs(cmd *cobra.Command, args []string) error {
	a, err := newApp(cmd.OutOrStdout())
	if err != nil {
		return err
	}
	return a.printJSON(a.cat.CabsMatching(firstArg(args)))
}

func runListMics(cmd *cobra.Command, args []string) error {
	a, err := newApp(cmd.OutOrStdout())
	if err != nil {
		return err
	}
	return a.printJSON(a.cat.MicsMatching(firstArg(args)))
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

func firstArg(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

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
