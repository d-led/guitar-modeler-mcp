package chainview

import (
	"bytes"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// chain is a preset with the shape a draft has: input, two blocks, output.
func chain() xchange.Preset {
	return xchange.Preset{
		Name:   "Tight Djent",
		Source: "sketch",
		Graph: xchange.Graph{
			Input:  "n1",
			Output: "n4",
			Nodes: []xchange.Node{
				{ID: "n1", Kind: xchange.KindInput},
				{ID: "n2", Kind: xchange.KindBlock, Block: &xchange.Block{Model: "AMP", Role: xchange.RoleAmp, Enabled: true}},
				{ID: "n3", Kind: xchange.KindBlock, Block: &xchange.Block{Model: "CAB", Role: xchange.RoleCab, Enabled: true}},
				{ID: "n4", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{{From: "n1", To: "n2"}, {From: "n2", To: "n3"}, {From: "n3", To: "n4"}},
		},
	}
}

// TestMermaidKeepsTheChainInSignalOrder: the diagram is the preset's own graph -
// its nodes, its edges - not a guess from the module order.
func TestMermaidKeepsTheChainInSignalOrder(t *testing.T) {
	diagram := Mermaid(chain())
	for _, want := range []string{"graph LR", "n1([IN])", `n2["AMP"]`, `n3["CAB"]`, "n4([OUT])", "n1 --> n2", "n2 --> n3", "n3 --> n4"} {
		if !strings.Contains(diagram, want) {
			t.Errorf("mermaid is missing %q:\n%s", want, diagram)
		}
	}
}

// TestABypassedBlockSaysSo: a chain diagram that hides a switch lies about the
// sound.
func TestABypassedBlockSaysSo(t *testing.T) {
	preset := chain()
	preset.Graph.Nodes[1].Block.Enabled = false
	if !strings.Contains(Mermaid(preset), `n2["AMP (off)"]`) {
		t.Fatalf("a bypassed block should say so:\n%s", Mermaid(preset))
	}
}

// TestTheChainRendersAsText: mermaid-ascii draws the labels, so a person reads the
// models rather than the node ids.
func TestTheChainRendersAsText(t *testing.T) {
	rendered, err := Render(chain(), 0)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	for _, want := range []string{"AMP", "CAB"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered chain is missing %q:\n%s", want, rendered)
		}
	}
}

// TestTheReportSaysWhereTheFilesWentAndDrawsTheChain: the feedback a console needs
// after `write` - the device, both files, and the chain.
func TestTheReportSaysWhereTheFilesWentAndDrawsTheChain(t *testing.T) {
	var out bytes.Buffer
	written := sketch.Written{Device: "Mooer GE200", Intermediate: "/tmp/tone.ir.json", DeviceFile: "/tmp/tone.mo"}
	if err := Report(&out, written, chain(), 0); err != nil {
		t.Fatalf("report: %v", err)
	}
	text := out.String()
	for _, want := range []string{`wrote "Tight Djent" for Mooer GE200`, "/tmp/tone.ir.json", "/tmp/tone.mo", "chain:", "AMP"} {
		if !strings.Contains(text, want) {
			t.Errorf("report is missing %q:\n%s", want, text)
		}
	}
}

// TestAWriterThatIsNotATerminalHasNoWidth: a pipe or a file keeps the whole
// diagram rather than guessing a console size.
func TestAWriterThatIsNotATerminalHasNoWidth(t *testing.T) {
	if width := Width(&bytes.Buffer{}); width != 0 {
		t.Fatalf("width = %d, want 0 for a non-terminal", width)
	}
}
