// Package chainview draws a preset's signal chain for a terminal: the blocks in
// signal order as a mermaid graph, rendered as text that fits the console it is
// printed to.
package chainview

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/render"
	"golang.org/x/term"

	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Mermaid turns a preset's graph into a mermaid flowchart: the input, every block
// in the order it is played, and the output, joined by the preset's own edges. A
// bypassed block says so, because a chain diagram that hides a switch is a diagram
// that lies about the sound.
func Mermaid(preset xchange.Preset) string {
	var b strings.Builder
	b.WriteString("graph LR\n")
	for _, node := range preset.Graph.Nodes {
		switch node.Kind {
		case xchange.KindInput:
			fmt.Fprintf(&b, "  %s([IN])\n", node.ID)
		case xchange.KindOutput:
			fmt.Fprintf(&b, "  %s([OUT])\n", node.ID)
		case xchange.KindBlock:
			if node.Block == nil {
				continue
			}
			label := node.Block.Model
			if !node.Block.Enabled {
				label += " (off)"
			}
			fmt.Fprintf(&b, "  %s[\"%s\"]\n", node.ID, strings.ReplaceAll(label, `"`, `'`))
		}
	}
	for _, edge := range preset.Graph.Edges {
		fmt.Fprintf(&b, "  %s --> %s\n", edge.From, edge.To)
	}
	return b.String()
}

// Render draws the chain as text within width columns; 0 leaves the width to the
// renderer. The layout is mermaid-ascii's, so a chain wider than the console is
// compacted rather than wrapped into nonsense.
func Render(preset xchange.Preset, width int) (string, error) {
	config, err := diagram.NewCLIConfig(false, false, false, 1, 4, 1, "LR")
	if err != nil {
		return "", err
	}
	config.MaxWidth = width
	rendered, _, err := render.RenderDiagramWithStatus(Mermaid(preset), config)
	return rendered, err
}

// Width is a terminal's width in columns, or 0 when the writer is not a terminal -
// a file or a pipe keeps the full diagram.
func Width(w io.Writer) int {
	file, ok := w.(*os.File)
	if !ok || !term.IsTerminal(int(file.Fd())) {
		return 0
	}
	width, _, err := term.GetSize(int(file.Fd()))
	if err != nil {
		return 0
	}
	return width
}

// Report tells a person what was written and where, then draws the chain it can
// play. It goes to the console's own stream, so the machine-readable report on
// stdout stays the only thing a pipe sees.
func Report(w io.Writer, written sketch.Written, preset xchange.Preset, width int) error {
	lines := []string{fmt.Sprintf("wrote %q for %s", preset.Name, written.Device)}
	lines = append(lines, "  neutral: "+written.Intermediate)
	if written.DeviceFile != "" {
		lines = append(lines, "  preset:  "+written.DeviceFile)
	}
	if err := writeLines(w, lines); err != nil {
		return err
	}
	chain, err := Render(writtenChain(written, preset), width)
	if err != nil {
		// A diagram that cannot be drawn is not a reason to hide the files.
		_, err = fmt.Fprintln(w, "chain: (could not be drawn: "+err.Error()+")")
		return err
	}
	if _, err := fmt.Fprintln(w, "chain:"); err != nil {
		return err
	}
	return writeLines(w, strings.Split(strings.TrimRight(chain, "\n"), "\n"))
}

// writtenChain is the chain the file actually plays: the device's own file read
// back, whose order a reorderable device may have changed, and the draft only when
// there is no file to read.
func writtenChain(written sketch.Written, draft xchange.Preset) xchange.Preset {
	if written.DeviceFile == "" {
		return draft
	}
	read, err := xchange.ReadFile(written.DeviceFile)
	if err != nil {
		return draft
	}
	return read
}

// writeLines prints lines one per line.
func writeLines(w io.Writer, lines []string) error {
	for _, line := range lines {
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return nil
}
