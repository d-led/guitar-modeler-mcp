// Package cmd wires the domain packages into a Cobra CLI.
package cmd

import (
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/design"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
)

// version is the release version, stamped at build time via -ldflags
// "-X github.com/d-led/guitar-modeler-mcp/cmd.version=<tag>" (goreleaser does
// this from the git tag). It is empty by default: an unstamped build falls back
// to the module version the Go toolchain recorded in the binary — see
// effectiveVersion.
var version = ""

// app bundles the shared dependencies for all commands. out is the writer the
// command prints its result to, so a caller (and a test) decides where output
// goes instead of every command writing to the process's stdout.
type app struct {
	cat     *catalog.Catalog
	builder *rig.Builder
	design  *design.Designer
	out     io.Writer
}

func newApp(out io.Writer) (*app, error) {
	cat := catalog.New()
	builder, err := rig.NewBuilder(cat)
	if err != nil {
		return nil, err
	}
	return &app{
		cat:     cat,
		builder: builder,
		design:  design.NewDesigner(cat),
		out:     out,
	}, nil
}

// Execute runs the root command.
func Execute() error {
	return newRootCmd().Execute()
}

// IsUsageError reports whether err is a command-line usage error (an unknown
// command or flag), for which showing the help is the useful response rather
// than a bare error line.
func IsUsageError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "unknown command") ||
		strings.Contains(msg, "unknown flag") ||
		strings.Contains(msg, "unknown shorthand flag") ||
		strings.Contains(msg, "flag needs an argument") ||
		strings.Contains(msg, "invalid argument")
}

// PrintHelp writes the root command's help to w.
func PrintHelp(w io.Writer) {
	root := newRootCmd()
	root.SetOut(w)
	_ = root.Help()
}

// Root returns the root command so a documentation generator can walk the
// command tree instead of parsing --help text.
func Root() *cobra.Command { return newRootCmd() }

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:                        "guitar-modeler-mcp",
		Short:                      "Design and write guitar-modeler presets",
		Long:                       "guitar-modeler-mcp exposes an MCP server and CLI for designing guitar presets: translate real-world hardware into device models and write preset files for the HeadRush Gigboard, Mooer, BOSS Waza Air, Yamaha THR, Neural DSP Quad Cortex and Valeton GP-200.",
		Version:                    versionDetails(),
		SilenceUsage:               true,
		SilenceErrors:              true,
		SuggestionsMinimumDistance: 2,
	}
	root.AddCommand(
		newServeCmd(),
		newCatalogCmd(),
		newModelsCmd(),
		newTranslateCmd(),
		newSearchCmd(),
		newFxPlacementCmd(),
		newDesignCmd(),
		newReportCmd(),
		newDecodeCmd(),
		newReadCmd(),
		newDiffCmd(),
		newLevelCmd(),
		newSetlistCmd(),
		newAnalyzeCmd(),
		newSketchCmd(),
		newRecipeCmd(),
		newConfigureCmd(),
		newChatCmd(),
		newValidateCmd(),
		newCompareCmd(),
		newMcpCmd(),
		newDeviceCmd(),
		newMapCmd(),
		newThrCmd(),
		newNuxCmd(),
	)
	return root
}
