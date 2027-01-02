// Package tools wires the domain packages into MCP tools.
//
// Each device family keeps its tools in one file: the schema a caller sees, the
// handler that does the work, and the report it returns sit together, while
// Register only names the families in the order the surface is published.
package tools

import (
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/design"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
)

// Register adds all tools to the server.
func (r *Registrar) Register(s *mcp.Server) {
	r.registerCommonTools(s)
	r.registerGigboardTools(s)
	r.registerMooerTools(s)
	r.registerMapTools(s)
	r.registerWazaTools(s)
	r.registerThrTools(s)
	r.registerGp200Tools(s)
	r.registerQcTools(s)
	r.registerNuxTools(s)
}

// Registrar binds the catalog, rig builder and designer to the MCP server.
type Registrar struct {
	cat     *catalog.Catalog
	builder *rig.Builder
	design  *design.Designer
}

// NewRegistrar creates a Registrar.
func NewRegistrar(cat *catalog.Catalog, b *rig.Builder, d *design.Designer) *Registrar {
	return &Registrar{cat: cat, builder: b, design: d}
}
