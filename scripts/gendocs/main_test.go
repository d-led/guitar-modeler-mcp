package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
)

func TestMindmapShowsTheNestedCommandTree(t *testing.T) {
	// given a root with a nested and a flat subcommand
	tree := commandNode{Name: "tool", Children: []commandNode{
		{Name: "catalog", Children: []commandNode{{Name: "amps"}}},
		{Name: "serve"},
	}}

	want := "```mermaid\nmindmap\n  root((tool))\n    catalog\n      amps\n    serve\n```\n"

	// then the diagram nests each command under its parent, in tree order
	if got := renderMindmap(tree); got != want {
		t.Fatalf("mindmap mismatch\n got:\n%s\nwant:\n%s", got, want)
	}
}

func TestCommandTableShowsEachCommandWithItsFullPath(t *testing.T) {
	// given a nested tree carrying summaries
	tree := commandNode{Name: "tool", Summary: "Design presets", Children: []commandNode{
		{Name: "catalog", Summary: "List models", Children: []commandNode{{Name: "amps", Summary: "List amps"}}},
	}}

	want := "| Command | Description |\n| --- | --- |\n" +
		"| `tool` | Design presets |\n" +
		"| `tool catalog` | List models |\n" +
		"| `tool catalog amps` | List amps |\n"

	// then every command is listed with the invocation that reaches it
	if got := renderCommandTable(tree); got != want {
		t.Fatalf("command table mismatch\n got:\n%s\nwant:\n%s", got, want)
	}
}

func TestToolTableShowsSortedArguments(t *testing.T) {
	// given one tool without arguments and one with three
	tools := []mcp.Tool{
		{
			Name:        "get_guide",
			Description: "Return the guide.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			Name:        "design_rig",
			Description: "Write a rig.",
			InputSchema: map[string]any{"properties": map[string]any{"name": nil, "fx": nil, "amp": nil}},
		},
	}

	want := "| Tool | Arguments | Purpose |\n| --- | --- | --- |\n" +
		"| `get_guide` | — | Return the guide. |\n" +
		"| `design_rig` | `amp`, `fx`, `name` | Write a rig. |\n"

	// then each tool row names its arguments in alphabetical order
	if got := renderToolTable(tools); got != want {
		t.Fatalf("tool table mismatch\n got:\n%s\nwant:\n%s", got, want)
	}
}

func TestTableCellKeepsOneValueOnOneRow(t *testing.T) {
	// given a description with a pipe and a line break
	// then both are neutralised so the markdown table keeps its shape
	if got := tableCell("a | b\nc"); got != `a \| b c` {
		t.Fatalf("tableCell = %q", got)
	}
}

func TestReplaceBlockSwapsOnlyTheMarkedRegion(t *testing.T) {
	// given a document with the markers around a stale block
	doc := "before\n" + readmeStart + "\nstale\n" + readmeEnd + "\nafter\n"

	// when the block is replaced
	got, err := replaceBlock(doc, readmeStart+"\nfresh\n"+readmeEnd)
	if err != nil {
		t.Fatalf("replaceBlock: %v", err)
	}

	// then the surrounding text is untouched
	if want := "before\n" + readmeStart + "\nfresh\n" + readmeEnd + "\nafter\n"; got != want {
		t.Fatalf("replaceBlock mismatch\n got:\n%q\nwant:\n%q", got, want)
	}
}

func TestReplaceBlockRefusesADocumentWithoutMarkers(t *testing.T) {
	// given a document that does not carry the markers
	// then the generator fails loudly instead of silently skipping the README
	if _, err := replaceBlock("no markers here", "block"); err == nil {
		t.Fatal("expected an error for a document without markers")
	}
}

func TestCommandTreeIncludesTheImplicitCommands(t *testing.T) {
	// given a command with a subcommand, as Execute would see it
	root := &cobra.Command{Use: "tool"}
	root.AddCommand(&cobra.Command{Use: "serve", Short: "Serve"})

	// when the tree is snapshotted
	names := make([]string, 0)
	for _, child := range commandTree(root).Children {
		names = append(names, child.Name)
	}

	// then the commands Cobra adds for the user are in the reference too
	for _, want := range []string{"serve", "help", "completion"} {
		if !slices.Contains(names, want) {
			t.Fatalf("tree commands %v missing %q", names, want)
		}
	}
}

func TestRunWritesReferenceAndRefreshesReadme(t *testing.T) {
	// given a workspace holding a README with a stale command map
	root := t.TempDir()
	readme := "# Readme\n\n" + readmeStart + "\nstale\n" + readmeEnd + "\n\nend\n"
	if err := os.WriteFile(filepath.Join(root, readmePath), []byte(readme), 0o644); err != nil {
		t.Fatal(err)
	}

	// when the generator runs
	if err := run(root); err != nil {
		t.Fatalf("run: %v", err)
	}

	// then the reference lists the real tools and the README shows the diagram
	reference, err := os.ReadFile(filepath.Join(root, referencePath))
	if err != nil {
		t.Fatalf("read reference: %v", err)
	}
	for _, want := range []string{"## CLI command tree", "## MCP tools", "`design_rig`", "`guitar-modeler-mcp serve`"} {
		if !strings.Contains(string(reference), want) {
			t.Fatalf("reference missing %q", want)
		}
	}

	updated, err := os.ReadFile(filepath.Join(root, readmePath))
	if err != nil {
		t.Fatalf("read readme: %v", err)
	}
	if strings.Contains(string(updated), "stale") {
		t.Fatal("stale command-map block survived")
	}
	if !strings.Contains(string(updated), "```mermaid") || !strings.HasSuffix(string(updated), "end\n") {
		t.Fatalf("readme block not replaced in place:\n%s", updated)
	}
}
