package thr

import (
	"strings"
	"testing"
)

// TestAPresetWithNoCabinetSaysTheCabinetIsBypassed: the .thrl6p of a preset that
// names no cabinet carries the bypass, so the unit plays without a speaker
// simulation. A card that only printed "CAB OFF" would leave the player to work
// out what stood in its place and what to do about it.
func TestAPresetWithNoCabinetSaysTheCabinetIsBypassed(t *testing.T) {
	card := Default().SetupCardHTML(Spec{Name: "No Cab", Amp: "CLEAN CLASSIC"})

	if !strings.Contains(card, "no cabinet is named") {
		t.Error("the card does not say the cabinet is bypassed")
	}
	if !strings.Contains(card, "--cab") {
		t.Error("the card does not say how to name a cabinet")
	}
}

// TestAPresetWithACabinetIsNotToldItHasNone: a chosen cabinet is what plays.
func TestAPresetWithACabinetIsNotToldItHasNone(t *testing.T) {
	card := Default().SetupCardHTML(Spec{Name: "Cab", Amp: "CLEAN CLASSIC", Cab: "American 2x12"})

	if strings.Contains(card, "no cabinet is named") {
		t.Error("the card says the cabinet is bypassed, and one was named")
	}
}
