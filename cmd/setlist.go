package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/setlist"
)

func newSetlistCmd() *cobra.Command {
	var (
		name string
		out  string
	)
	cmd := &cobra.Command{
		Use:     "setlist <file.rig>...",
		Short:   "Write a .setlist binding the given rig files in order",
		Example: `  guitar-modeler-mcp setlist --name "Ballad" --out Setlists Rigs/clean.rig Rigs/drive.rig Rigs/solo.rig`,
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			entries := make([]setlist.Entry, 0, len(args))
			for _, p := range args {
				file, err := readRigFile(p)
				if err != nil {
					return err
				}
				entries = append(entries, setlist.Entry{ID: file.ID, Name: file.Name()})
			}

			sl, err := setlist.New(name, entries)
			if err != nil {
				return err
			}
			path, err := sl.Write(out)
			if err != nil {
				return err
			}
			var listing strings.Builder
			fmt.Fprintf(&listing, "Setlist %q written to %s\n", sl.Name(), path)
			for i, e := range entries {
				fmt.Fprintf(&listing, "  %d. %s\n", i+1, e.Name)
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), listing.String())
			return err
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "setlist name (required)")
	cmd.Flags().StringVar(&out, "out", ".", "output directory")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}
