package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// TestTheRecipeWizardNeedsOnlyChoices: `recipe apply` with nothing named offers
// the shelf, the devices and the recipe's effects, and writes the preset from the
// answers alone.
func TestTheRecipeWizardNeedsOnlyChoices(t *testing.T) {
	dir := t.TempDir()
	answers := strings.NewReader("3\n4\n1\n") // Classic Crunch, thr, keep the delay

	out, err := runCLIWithInput(t, answers, "recipe", "apply", "--out", dir)
	if err != nil {
		t.Fatalf("the recipe wizard: %v", err)
	}
	report := decodeSketchReport(t, out)
	if !strings.HasSuffix(report.DeviceFile, ".thrl6p") {
		t.Fatalf("device file = %q, want the THR's own preset", report.DeviceFile)
	}
	draft := readDraft(t, report.Intermediate)
	if draft.Name != "Classic Crunch" {
		t.Errorf("the preset is called %q, want the recipe's own name", draft.Name)
	}
	if len(fxBlocks(draft)) == 0 {
		t.Error("the delay was kept, so an effect block should be in the chain")
	}
}

// TestTheRecipeWizardCanDropAnEffect: the recipe is a starting point, and a
// person who does not want its echo says so at the question.
func TestTheRecipeWizardCanDropAnEffect(t *testing.T) {
	dir := t.TempDir()
	answers := strings.NewReader("3\n4\n2\n") // Classic Crunch, thr, drop the delay

	out, err := runCLIWithInput(t, answers, "recipe", "apply", "--out", dir)
	if err != nil {
		t.Fatalf("the recipe wizard: %v", err)
	}
	draft := readDraft(t, decodeSketchReport(t, out).Intermediate)
	if blocks := fxBlocks(draft); len(blocks) != 0 {
		t.Errorf("the effect was dropped, so no effect block should remain: %+v", blocks)
	}
	if amp := blockOfRoleIn(t, draft, "amp"); amp.Model == "" {
		t.Error("dropping an effect must not drop the amp")
	}
}

// TestASketchWithoutAFileOffersTheRecordings: running `sketch` with no argument
// asks which recording to read rather than refusing.
func TestASketchWithoutAFileOffersTheRecordings(t *testing.T) {
	dir := t.TempDir()
	copyFixture(t, filepath.Join("..", "internal", "audio", "testdata", "tone-440.mp3"), dir)
	t.Chdir(dir)

	out, err := runCLIWithInput(t, strings.NewReader("1\n"), "sketch", "--device", "thr")
	if err != nil {
		t.Fatalf("sketch with no file: %v", err)
	}
	report := decodeSketchReport(t, out)
	if !strings.HasSuffix(report.DeviceFile, ".thrl6p") {
		t.Fatalf("device file = %q, want the THR's own preset", report.DeviceFile)
	}
}

// readDraft is the neutral preset the command wrote.
func readDraft(t *testing.T, path string) xchange.Preset {
	t.Helper()
	draft, err := xchange.ReadFile(path)
	if err != nil {
		t.Fatalf("read the draft: %v", err)
	}
	return draft
}

// fxBlocks are the effect blocks in a chain.
func fxBlocks(draft xchange.Preset) []xchange.Block {
	var blocks []xchange.Block
	for _, block := range draft.Blocks() {
		if block.Role == xchange.RoleFX {
			blocks = append(blocks, block)
		}
	}
	return blocks
}

// copyFixture puts a test fixture into a working directory.
func copyFixture(t *testing.T, fixture, dir string) {
	t.Helper()
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatalf("read the fixture: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, filepath.Base(fixture)), data, 0o600); err != nil {
		t.Fatalf("write the fixture: %v", err)
	}
}
