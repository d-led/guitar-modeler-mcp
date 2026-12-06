package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/htmlreport"
)

func newReportCmd() *cobra.Command {
	var (
		rigFile string
		note    string
		out     string
	)
	cmd := &cobra.Command{
		Use:   "report",
		Short: "Render an HTML report for an existing .rig file",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a, err := newApp(cmd.OutOrStdout())
			if err != nil {
				return err
			}
			file, err := readRigFile(rigFile)
			if err != nil {
				return err
			}
			html, err := htmlreport.Render(file, note, a.cat)
			if err != nil {
				return err
			}
			dir := out
			if dir == "" {
				dir = filepath.Dir(rigFile)
			}
			htmlPath := filepath.Join(dir, file.Name()+".gigboard.html")
			if err := fileutil.WriteFile(htmlPath, []byte(html)); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Report: %s\n", htmlPath)
			return err
		},
	}
	cmd.Flags().StringVar(&rigFile, "rig", "", "path to the .rig file (required)")
	cmd.Flags().StringVar(&note, "note", "", "note annotation")
	cmd.Flags().StringVar(&out, "out", "", "output directory (default: same as the rig file)")
	_ = cmd.MarkFlagRequired("rig")
	return cmd
}
