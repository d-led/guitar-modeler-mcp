package tools

import (
	"path/filepath"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

// validate_preset is how an agent asks "will this chain play" instead of
// reading the chain itself, so both answers - yes and no - have to come back
// with something it can act on.
func TestIntegrationValidatePresetSaysAPlainChainPlays(t *testing.T) {
	server := newIntegrationServer(t)
	path := writeNeutralChain(t, t.TempDir(), "Good", ampAndCab()...)

	out := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name":      "validate_preset",
		"arguments": map[string]any{"preset_file": path},
	}))

	mustContain(t, out, `"playable": true`, `"source": "ir"`)
}

func TestIntegrationValidatePresetNamesACabBeforeTheAmp(t *testing.T) {
	server := newIntegrationServer(t)
	blocks := []xchange.Block{
		{Model: "Cab", Role: xchange.RoleCab},
		{Model: "Amp", Role: xchange.RoleAmp},
	}
	path := writeNeutralChain(t, t.TempDir(), "Backwards", blocks...)

	out := resultText(t, rpc(t, server, 1, "tools/call", map[string]any{
		"name":      "validate_preset",
		"arguments": map[string]any{"preset_file": path},
	}))

	mustContain(t, out, `"playable": false`, "cab-after-amp", "before the amp")
}

// ampAndCab is the ordinary chain the tool writes: an amp with its cabinet.
func ampAndCab() []xchange.Block {
	return []xchange.Block{
		{Model: "Amp", Role: xchange.RoleAmp},
		{Model: "Cab", Role: xchange.RoleCab},
	}
}

// writeNeutralChain writes a serial chain of the blocks given as a neutral
// preset, so a test has a preset file to check.
func writeNeutralChain(t *testing.T, dir, name string, blocks ...xchange.Block) string {
	t.Helper()
	nodes := []xchange.Node{{ID: "in", Kind: xchange.KindInput}}
	edges := []xchange.Edge{}
	from := "in"
	for i := range blocks {
		id := string(rune('a' + i))
		nodes = append(nodes, xchange.Node{ID: id, Kind: xchange.KindBlock, Block: &blocks[i]})
		edges = append(edges, xchange.Edge{From: from, To: id})
		from = id
	}
	nodes = append(nodes, xchange.Node{ID: "out", Kind: xchange.KindOutput})
	edges = append(edges, xchange.Edge{From: from, To: "out"})

	path := filepath.Join(dir, name+".ir.json")
	preset := xchange.Preset{
		Name:    name,
		Source:  convert.DeviceIR,
		Version: xchange.CurrentVersion,
		Graph:   xchange.Graph{Input: "in", Output: "out", Nodes: nodes, Edges: edges},
	}
	if err := xchange.WriteFile(path, preset); err != nil {
		t.Fatalf("write the preset: %v", err)
	}
	return path
}
