package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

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
		Use:   "report [rig file]",
		Short: "Render an HTML report for an existing .rig file",
		Long: "Render an HTML report for an existing .rig file: the file is the argument, " +
			"or the rig flag, and naming two different files is refused rather than guessed between.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := newApp(cmd.OutOrStdout())
			if err != nil {
				return err
			}
			named, err := rigPath(rigFile, args)
			if err != nil {
				return err
			}
			file, err := readRigFile(named)
			if err != nil {
				return err
			}
			html, err := htmlreport.Render(file, note, a.cat)
			if err != nil {
				return err
			}
			dir := out
			if dir == "" {
				dir = filepath.Dir(named)
			}
			htmlPath := filepath.Join(dir, file.Name()+".gigboard.html")
			if err := fileutil.WriteFile(htmlPath, []byte(html)); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Report: %s\n", htmlPath)
			return err
		},
	}
	cmd.Flags().StringVar(&rigFile, "rig", "", "path to the .rig file")
	cmd.Flags().StringVar(&note, "note", "", "note annotation")
	cmd.Flags().StringVar(&out, "out", "", "output directory (default: same as the rig file)")
	return cmd
}

// rigPath is the rig file a person named: the argument, the flag, or both when
// they agree. Two different files is a question with two answers, so it is asked
// again rather than guessed between.
func rigPath(flag string, args []string) (string, error) {
	if len(args) == 0 {
		if named := strings.TrimSpace(flag); named != "" {
			return named, nil
		}
		return "", fmt.Errorf("name the .rig file: report <file> or --rig <file>")
	}
	if named := strings.TrimSpace(flag); named != "" && named != args[0] {
		return "", fmt.Errorf("two rig files: %q as the argument and %q as the rig flag", args[0], named)
	}
	return args[0], nil
}
