package nuxcard

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/nux"
	"github.com/d-led/guitar-modeler-mcp/internal/nuxmk2"
)

// writePatch writes a Plug Pro patch container holding one amp.
func writePatch(t *testing.T, dir string) string {
	t.Helper()
	p, err := nux.Build(nux.Mighty, nux.Spec{Name: "Card Test", Blocks: []nux.Block{{Model: "Tweedy"}}})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	path := filepath.Join(dir, "Card Test.mppropatch")
	if err := nux.WritePatchFile(path, p); err != nil {
		t.Fatalf("WritePatchFile: %v", err)
	}
	return path
}

// writeLink writes a QR link of a unit.
func writeLink(t *testing.T, dir string, unit nux.Model) string {
	t.Helper()
	p, err := nux.Build(unit.Tables(), nux.Spec{Name: "Card Test", Blocks: []nux.Block{{Model: "Tweedy"}}})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	path := filepath.Join(dir, "Card Test.nuxqr")
	if err := nux.WriteFor(path, unit, p); err != nil {
		t.Fatalf("WriteFor: %v", err)
	}
	return path
}

// A patch container does not say which unit wrote it, so the card is drawn for
// the unit named, and carries the preset as the link the app scans.
func TestAPatchGetsItsUnitsCard(t *testing.T) {
	dir := t.TempDir()

	card, err := ForFile(writePatch(t, dir), "mightyplugpro", "")
	if err != nil {
		t.Fatalf("ForFile: %v", err)
	}
	if card.Unit != "NUX Mighty Plug Pro" {
		t.Errorf("the card is for %q, want the Plug Pro", card.Unit)
	}
	if !strings.Contains(card.HTML, nux.QRPrefix) || !strings.Contains(card.HTML, "<svg") {
		t.Error("the card carries no QR code of the preset")
	}
}

// A QR link names its own unit, so no model is needed: the Mighty 40 MKII's
// own table draws its card.
func TestAQRLinkOfTheMighty40DrawsItsCard(t *testing.T) {
	unit, ok := nux.ModelByName("mighty40mk2")
	if !ok {
		t.Fatal("the Mighty 40 MKII is not a known unit")
	}

	card, err := ForFile(writeLink(t, t.TempDir(), unit), "", "")
	if err != nil {
		t.Fatalf("ForFile: %v", err)
	}
	if card.Unit != "NUX Mighty 40 MKII" {
		t.Errorf("the card is for %q, want the Mighty 40 MKII", card.Unit)
	}
	if !strings.Contains(card.HTML, "Tweedy") {
		t.Error("the card does not name the amp the link carries")
	}
}

// A MKII link is a NUX link too: it gets a card with its own model list.
func TestAMKIILinkGetsACard(t *testing.T) {
	unit := nuxmk2.Default()
	path := filepath.Join(t.TempDir(), "Mk2 Tone.nuxqr")
	if err := nuxmk2.WriteFile(path, unit, nuxmk2.New()); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	card, err := ForFile(path, "", "")
	if err != nil {
		t.Fatalf("ForFile: %v", err)
	}
	if card.Unit != unit.Display {
		t.Errorf("the card is for %q, want %q", card.Unit, unit.Display)
	}
	if !strings.Contains(card.HTML, nux.QRPrefix) {
		t.Error("the MKII card carries no QR link")
	}
}

// A patch container without a unit name cannot be drawn: the units disagree
// about the model list, so guessing would print the wrong knobs.
func TestAPatchWithoutAUnitIsRefused(t *testing.T) {
	if _, err := ForFile(writePatch(t, t.TempDir()), "", ""); err == nil {
		t.Fatal("a patch with no unit named got a card")
	}
}
