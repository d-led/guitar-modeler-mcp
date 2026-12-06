package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Installing into a workspace is the target a test can observe: it writes the
// entry next to the project, so a caller can commit it with the workspace.
func TestMcpInstallWritesTheWorkspaceConfig(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	if err := runCLI("mcp", "install", "--target", "workspace", "--command", "/opt/fake/guitar-modeler-mcp"); err != nil {
		t.Fatalf("mcp install: %v", err)
	}

	body, err := os.ReadFile(filepath.Join(dir, ".vscode", "mcp.json"))
	if err != nil {
		t.Fatalf("read workspace config: %v", err)
	}
	for _, want := range []string{serverName, "/opt/fake/guitar-modeler-mcp", `"serve"`} {
		if !strings.Contains(string(body), want) {
			t.Errorf("workspace config missing %q:\n%s", want, body)
		}
	}
}

// Installing the same server twice must not rewrite the file, so a repeated
// run leaves the caller's config untouched.
func TestMcpInstallTwiceLeavesTheConfigAlone(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	args := []string{"mcp", "install", "--target", "workspace", "--command", "/opt/fake/guitar-modeler-mcp"}

	if err := runCLI(args...); err != nil {
		t.Fatalf("first mcp install: %v", err)
	}
	path := filepath.Join(dir, ".vscode", "mcp.json")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read workspace config: %v", err)
	}

	if err := runCLI(args...); err != nil {
		t.Fatalf("second mcp install: %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read workspace config: %v", err)
	}
	if string(before) != string(after) {
		t.Fatalf("the second install rewrote the config:\nbefore %s\nafter  %s", before, after)
	}
}

// A client name the tool does not know is the caller's mistake, and the error
// has to name the ones it does know.
func TestMcpInstallRefusesAnUnknownTarget(t *testing.T) {
	err := runCLI("mcp", "install", "--target", "novacode")
	if err == nil {
		t.Fatal("mcp install accepted an unknown target")
	}
	for _, want := range []string{"novacode", "vscode", "workspace", "claude"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not name %q: %v", want, err)
		}
	}
}
