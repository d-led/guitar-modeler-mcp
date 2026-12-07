package cmd

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// TestTheWizardAnswersItsWayToAPreset: the same questions the flags answer can be
// answered at the terminal, and the preset that comes out is the device's own.
func TestTheWizardAnswersItsWayToAPreset(t *testing.T) {
	dir := t.TempDir()
	answers := strings.NewReader("4\n1\n3\n4\n1\n") // thr, guitar, crunch, hall, no echo

	out, err := runCLIWithInput(t, answers, "configure", "--out", dir)
	if err != nil {
		t.Fatalf("the wizard: %v", err)
	}
	report := decodeSketchReport(t, out)
	if !strings.HasSuffix(report.DeviceFile, ".thrl6p") {
		t.Fatalf("device file = %q, want the THR's own preset", report.DeviceFile)
	}

	draft, err := xchange.ReadFile(report.Intermediate)
	if err != nil {
		t.Fatalf("read the draft: %v", err)
	}
	if draft.Name != "Crunch hall" {
		t.Errorf("the preset is called %q, want it named after the answers", draft.Name)
	}
	if reverb := blockOfRoleIn(t, draft, "fx"); reverb.Model != "Hall" {
		t.Errorf("the space answered was hall, and the reverb is %q", reverb.Model)
	}
}

// runCLIWithInput runs the command with a person's answers on the input, which
// is how a scripted session drives the wizard.
func runCLIWithInput(t *testing.T, answers io.Reader, args ...string) (string, error) {
	t.Helper()

	terminal, err := os.CreateTemp(t.TempDir(), "answers")
	if err != nil {
		t.Fatalf("make the answer file: %v", err)
	}
	if _, err := io.Copy(terminal, answers); err != nil {
		t.Fatalf("write the answers: %v", err)
	}
	_, _ = terminal.Seek(0, io.SeekStart)

	saved := os.Stdin
	os.Stdin = terminal
	defer func() { os.Stdin = saved; _ = terminal.Close() }()

	return runCLIOutput(args...)
}
