package cmd

import (
	"context"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/tools"
)

func newServeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Args:  noArgs,
		Short: "Run the MCP server over stdio",
		Long:  "Serve the Model Context Protocol over stdin/stdout so an agent can design and write guitar presets.",
		RunE: func(_ *cobra.Command, _ []string) error {
			logStartup()
			server, err := NewServer()
			if err != nil {
				return err
			}
			return server.Run(context.Background(), os.Stdin, os.Stdout)
		},
	}
}

// NewServer builds the MCP server with every tool registered, without running
// it, so a documentation generator can list the same tools the server exposes.
// The server answers on stdout with JSON-RPC, so the tools it registers get a
// writer that goes nowhere rather than the process's stdout.
func NewServer() (*mcp.Server, error) {
	a, err := newApp(io.Discard)
	if err != nil {
		return nil, err
	}
	server := mcp.NewServer(serverName, effectiveVersion())
	tools.NewRegistrar(a.cat, a.builder, a.design).Register(server)
	return server, nil
}
