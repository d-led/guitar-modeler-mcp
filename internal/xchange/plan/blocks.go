package plan

import "github.com/d-led/guitar-modeler-mcp/internal/xchange"

// ReasonText renders why a block did not travel onto the target.
func (e Entry) ReasonText() string {
	if e.Reason != "" {
		return e.Reason
	}
	return "no target model"
}

// BlocksByModel indexes the preset's blocks by the model name an entry names.
func BlocksByModel(p xchange.Preset) map[string]xchange.Block {
	out := make(map[string]xchange.Block, len(p.Graph.Nodes))
	for _, n := range p.Graph.Nodes {
		if n.Kind != xchange.KindBlock || n.Block == nil {
			continue
		}
		if _, ok := out[n.Block.Model]; !ok {
			out[n.Block.Model] = *n.Block
		}
	}
	return out
}
