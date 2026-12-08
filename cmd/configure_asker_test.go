package cmd

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/configure"
)

// TestGumAsksWhenItIsInstalled: the wizard a person already has stays the one
// they get, rather than being replaced by the built-in menu.
func TestGumAsksWhenItIsInstalled(t *testing.T) {
	speaker, done := askerWith(true, true)
	defer done()

	if _, ok := speaker.(configure.Gum); !ok {
		t.Fatalf("with gum installed and a terminal, the questions go to %T, want gum", speaker)
	}
}

// TestTheBuiltInWizardAsksWhenGumIsMissing: the same questions must still be
// available on a machine where nothing was installed.
func TestTheBuiltInWizardAsksWhenGumIsMissing(t *testing.T) {
	speaker, done := askerWith(false, true)
	defer done()

	if _, ok := speaker.(*configure.Terminal); !ok {
		t.Fatalf("without gum the built-in wizard should ask, got %T", speaker)
	}
}

// TestNobodyAsksWithoutATerminal: a script has nobody to ask, so the flags have
// to carry the answers.
func TestNobodyAsksWithoutATerminal(t *testing.T) {
	speaker, done := askerWith(true, false)
	defer done()

	if speaker != nil {
		t.Fatalf("with no terminal nothing should ask, got %T", speaker)
	}
}
