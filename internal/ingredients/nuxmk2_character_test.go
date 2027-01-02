package ingredients

import (
	"slices"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
)

// TestAMightyAmpCarriesTheSameModelsAsTheMighty: the two Mighty Amp units run
// the shared Mighty amplifier and cabinet list, so an ingredient of that family
// carries the same hardware name, gain class and aliases the Plug Pro's does.
func TestAMightyAmpCarriesTheSameModelsAsTheMighty(t *testing.T) {
	for _, device := range []string{"mightylitemk2", "mighty8btmk2"} {
		for _, name := range []string{"Plexi 100", "Brit 800", "Deluxe Rvb"} {
			mine, ok := nuxModelNamed(t, device, name)
			if !ok {
				t.Fatalf("%s has no %s", device, name)
			}
			theirs, ok := nuxModelNamed(t, "mightyplugpro", name)
			if !ok {
				t.Fatalf("the Mighty has no %s", name)
			}
			if mine.Ref != theirs.Ref {
				t.Errorf("%s: %s stands for %q, the Mighty's for %q", device, name, mine.Ref, theirs.Ref)
			}
			if cookbook.GainOf(mine.Tags) != cookbook.GainOf(theirs.Tags) {
				t.Errorf("%s: %s carries gain %q, the Mighty's %q",
					device, name, cookbook.GainOf(mine.Tags), cookbook.GainOf(theirs.Tags))
			}
			if len(mine.Aliases) != len(theirs.Aliases) {
				t.Errorf("%s: %s goes by %v, the Mighty's by %v", device, name, mine.Aliases, theirs.Aliases)
			}
		}
	}
}

// TestAMightyAmpLeavesOutTheAmpsItsPickerLeavesOut: the Mighty Amp amplifier
// list is the shared list minus eight models, so a draft for the unit cannot
// pick one the unit does not offer.
func TestAMightyAmpLeavesOutTheAmpsItsPickerLeavesOut(t *testing.T) {
	for _, name := range []string{"Twin Reverb", "Match D30", "Uber HiGain", "Vibro King"} {
		if _, ok := nuxModelNamed(t, "mightylitemk2", name); ok {
			t.Errorf("the Mighty Amp catalog offers %s, which its picker leaves out", name)
		}
	}
}

// TestAMightyAmpEffectCarriesTheHardwareTheMightyNames: an effect the unit runs
// under its own list still names the gear the shared catalog names for it, and
// the two models the unit's list spells differently land on their hardware.
func TestAMightyAmpEffectCarriesTheHardwareTheMightyNames(t *testing.T) {
	want := map[string]string{
		"T Screamer": "Ibanez TS9",
		"PH 100":     "MXR Phase 100",
		"Digital":    "Boss DD-7",
	}
	for name, hardware := range want {
		item, ok := nuxModelNamed(t, "mightylitemk2", name)
		if !ok {
			t.Fatalf("the Mighty Amp catalog has no %s", name)
		}
		if item.Ref != hardware {
			t.Errorf("%s stands for %q, want %q", name, item.Ref, hardware)
		}
	}
}

// TestAMightyAmpCatalogCoversTheUnitsOwnEffectHeads: the unit's four effect
// heads hold its own lists, tagged with the feature each head is for.
func TestAMightyAmpCatalogCoversTheUnitsOwnEffectHeads(t *testing.T) {
	want := map[string]string{
		"T Screamer": "drive",
		"CE-1":       "mod",
		"Phi Delay":  "delay",
		"Room":       "reverb",
	}
	for name, primary := range want {
		item, ok := nuxModelNamed(t, "mightylitemk2", name)
		if !ok {
			t.Fatalf("the Mighty Amp catalog has no %s", name)
		}
		if !slices.Contains(item.Tags, cookbook.PrimaryFX(primary)) {
			t.Errorf("%s carries tags %v, want the %q feature", name, item.Tags, primary)
		}
	}
}
