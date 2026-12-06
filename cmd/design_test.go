package cmd

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runCLI executes one command line the way a user would and returns its error.
func runCLI(args ...string) error {
	_, err := runCLIOutput(args...)
	return err
}

// runCLIOutput executes one command line and returns what it printed, so a test
// can read a command's answer instead of only its side effects.
func runCLIOutput(args ...string) (string, error) {
	var out strings.Builder
	root := newRootCmd()
	root.SetOut(&out)
	root.SetErr(io.Discard)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

// `design` is the command-line face of the same designer the MCP server uses,
// so a flag the parser accepts has to end up in a rig and its report. The
// files carry the device's own upper-case patch name, whatever case the caller
// typed.
func TestDesignCommandWritesRigAndReport(t *testing.T) {
	dir := t.TempDir()

	err := runCLI("design", "--name", "CLI Check", "--amp", "Marshall JCM800",
		"--fx", `[{"type":"Tape Echo","enabled":true}]`, "--out", dir)
	if err != nil {
		t.Fatalf("design: %v", err)
	}

	for _, want := range []string{"CLI CHECK.rig", "CLI CHECK.gigboard.html"} {
		if _, err := os.Stat(filepath.Join(dir, want)); err != nil {
			t.Errorf("design did not write %s: %v", want, err)
		}
	}
}

// A malformed flag is the caller's mistake, so the command has to name the
// flag that carried it rather than fail somewhere inside the designer.
func TestDesignCommandNamesTheFlagItCouldNotParse(t *testing.T) {
	err := runCLI("design", "--name", "CLI Check", "--amp", "Marshall JCM800",
		"--fx", "not json", "--out", t.TempDir())
	if err == nil {
		t.Fatal("design accepted malformed --fx JSON")
	}
	if !strings.Contains(err.Error(), "--fx") {
		t.Fatalf("error does not name the flag: %v", err)
	}
}
