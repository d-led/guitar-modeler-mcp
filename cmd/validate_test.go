package cmd

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

// `validate` is the answer to "will this chain play" for a preset a person
// already has, so it has to read the file the tool itself writes.
func TestValidatePassesThePresetTheToolWrote(t *testing.T) {
	dir := t.TempDir()

	out, err := runCLIOutput("configure", "--device", "gigboard", "--gain", "crunch",
		"--room", "plate", "--out", dir)
	if err != nil {
		t.Fatalf("configure: %v", err)
	}
	report := decodeSketchReport(t, out)

	validated, err := runCLIOutput("validate", report.DeviceFile)
	if err != nil {
		t.Fatalf("validate the preset the tool wrote: %v\n%s", err, validated)
	}
	if !strings.Contains(validated, `"playable": true`) {
		t.Errorf("a drafted amp and cab should play, got:\n%s", validated)
	}
}

// TestValidateRefusesACabBeforeTheAmp: the file loads, and the chain still does
// not play, so the command says which rule and returns an error a script sees.
func TestValidateRefusesACabBeforeTheAmp(t *testing.T) {
	path := writeChain(t, t.TempDir(), "Backwards",
		xchange.Block{Model: "Cab", Role: xchange.RoleCab},
		xchange.Block{Model: "Amp", Role: xchange.RoleAmp},
	)

	out, err := runCLIOutput("validate", path)
	if err == nil {
		t.Fatalf("a cab before the amp should not pass:\n%s", out)
	}
	if !strings.Contains(err.Error(), "cab") {
		t.Errorf("the error should say what will not play, got %q", err)
	}
	if !strings.Contains(out, "cab-after-amp") {
		t.Errorf("the report should name the rule that spoke, got:\n%s", out)
	}
}

// writeChain writes a serial chain of the blocks given as a neutral preset, so a
// test has a preset to check.
func writeChain(t *testing.T, dir, name string, blocks ...xchange.Block) string {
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
