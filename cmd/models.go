package cmd

import (
	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
)

// modelRow is one name a device can be asked for, in the shape every device
// shares rather than the Gigboard's own catalog shape.
type modelRow struct {
	Model   string   `json:"model"`
	Kind    string   `json:"kind"`
	BasedOn string   `json:"based_on,omitempty"`
	Tags    []string `json:"tags,omitempty"`
	Knobs   []string `json:"knobs,omitempty"`
}

func newModelsCmd() *cobra.Command {
	var kind string
	cmd := &cobra.Command{
		Use:   "models <device> [words...]",
		Short: "List the model names a device can be asked for by name",
		Long: "Every device this tool drafts for, reduced to the names the --amp and --cab flags " +
			"take: the model, the hardware it emulates and its tags. Words narrow the list and must " +
			"each appear in the name, an alias, the hardware or a tag, with case and spacing left " +
			"out (jtm45 finds JTM 45). `catalog` shows the Gigboard's own " +
			"catalog in full; this shows any device's names, which is what a draft asks for when " +
			"the catalog does not tag its amps by gain character.",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			found, err := ingredients.Find(args[0], kind, args[1:])
			if err != nil {
				return err
			}
			rows := make([]modelRow, 0, len(found))
			for _, ing := range found {
				rows = append(rows, modelRow{
					Model: ing.Name, Kind: ing.Kind, BasedOn: ing.Ref, Tags: ing.Tags, Knobs: ing.Params,
				})
			}
			return printJSON(cmd.OutOrStdout(), rows)
		},
	}
	cmd.Flags().StringVar(&kind, "kind", "", "restrict to "+cookbook.KindAmp+" (with the bass amps), "+
		cookbook.KindCab+" or "+cookbook.KindFX)
	return cmd
}
