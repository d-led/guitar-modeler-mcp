package cmd

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestTheCLIReferenceCoversEveryCommand: docs/cli.md is generated, so a page
// that is missing a command is a page that silently lies about what the tool
// can do. The generator takes its list of commands from the command tree; this
// test holds it to the tree the binary actually has.
func TestTheCLIReferenceCoversEveryCommand(t *testing.T) {
	// given the page and the commands the tool offers
	page := readCLIReference(t)
	root := Root()
	root.InitDefaultHelpCmd()
	root.InitDefaultCompletionCmd()
	commands := visibleCommandPaths(root, "guitar-modeler-mcp")

	// then every command has a section, and no section is left over
	if missing := differences(commands, page); len(missing) > 0 {
		t.Errorf("docs/cli.md has no section for: %s\nregenerate with bash scripts/gen-cli-help.sh",
			strings.Join(missing, ", "))
	}
	if stale := differences(page, commands); len(stale) > 0 {
		t.Errorf("docs/cli.md describes commands the tool does not have: %s\nregenerate with bash scripts/gen-cli-help.sh",
			strings.Join(stale, ", "))
	}
}

// readCLIReference returns the command headings of the generated CLI reference.
func readCLIReference(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile("../docs/cli.md")
	if err != nil {
		t.Fatalf("read the CLI reference: %v", err)
	}
	heading := regexp.MustCompile("(?m)^## `([^`]+)`$")
	var commands []string
	for _, match := range heading.FindAllStringSubmatch(string(raw), -1) {
		commands = append(commands, match[1])
	}
	return commands
}

// visibleCommandPaths is every command the user can type, spelled in full, each
// parent before its children.
func visibleCommandPaths(c *cobra.Command, path string) []string {
	paths := []string{path}
	for _, child := range c.Commands() {
		if !child.Hidden {
			paths = append(paths, visibleCommandPaths(child, path+" "+child.Name())...)
		}
	}
	return paths
}

// differences returns the entries of want that have no counterpart in have.
func differences(want, have []string) []string {
	present := map[string]bool{}
	for _, entry := range have {
		present[entry] = true
	}
	var missing []string
	for _, entry := range want {
		if !present[entry] {
			missing = append(missing, entry)
		}
	}
	sort.Strings(missing)
	return missing
}
