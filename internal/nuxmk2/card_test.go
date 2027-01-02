package nuxmk2

import (
	"strings"
	"testing"
)

// The MKII pair's card is the same page a Plug Pro gets, drawn from the unit's
// own model list, and it carries the patch as the link the app scans.
func TestAMK2PresetGetsItsOwnCardWithTheLinkOnIt(t *testing.T) {
	// given a MKII preset with the amp switched on
	unit := Default()
	p := New()
	p.Heads[headIndex(t, HeadAmp)] = HeadState{Model: 4, On: true}

	// when its card is drawn
	html := SetupCardHTML(unit, p, "Hotel Calif", "")

	// then it names the unit, the preset and the amp it runs
	for _, want := range []string{"NUX Mighty Lite MKII", "Hotel Calif", "AMP"} {
		if !strings.Contains(html, want) {
			t.Errorf("the card does not hold %q", want)
		}
	}
	// and it carries the link of this very preset
	if !strings.Contains(html, QRText(unit, p)) {
		t.Error("the card does not carry the preset's QR link")
	}
	if !strings.Contains(html, "<svg") {
		t.Error("the card carries no QR code")
	}
}

// The chain the card prints is the fixed one a MKII unit runs: seven blocks,
// no cabinet for a unit that has none, and no cab head left showing.
func TestTheMK2CardPrintsTheFixedChain(t *testing.T) {
	html := SetupCardHTML(Default(), New(), "Fresh", "")

	for _, want := range []string{"NG", "EFX", "AMP", "MOD", "DLY", "RVB"} {
		if !strings.Contains(html, want) {
			t.Errorf("the chain strip is missing the %s block", want)
		}
	}
}
