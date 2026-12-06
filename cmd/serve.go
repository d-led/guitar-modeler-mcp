package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/tools"
)

func newServeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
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
func NewServer() (*mcp.Server, error) {
	a, err := newApp()
	if err != nil {
		return nil, err
	}
	server := mcp.NewServer(serverName, effectiveVersion())
	tools.NewRegistrar(a.cat, a.builder, a.design, a.table).Register(server)
	return server, nil
}
