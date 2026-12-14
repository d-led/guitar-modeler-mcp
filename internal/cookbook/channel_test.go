package cookbook

import "testing"

// TestTheChannelTheSourceWasOnIsTheChannelItReaches: a catalog can list one
// amplifier's channels as separate models - the Gigboard's 99 PV51 II Clean,
// Crunch and Lead all stand for the Peavey 5150 II - and then the hardware word
// alone names all three. The gain character says which channel was played.
func TestTheChannelTheSourceWasOnIsTheChannelItReaches(t *testing.T) {
	channels := []Ingredient{
		NewIngredient("gigboard", KindAmp, "99 PV51 II Clean", "Peavey 5150 II", "clean", "clean", ""),
		NewIngredient("gigboard", KindAmp, "99 PV51 II Crunch", "Peavey 5150 II", "crunch", "crunch", ""),
		NewIngredient("gigboard", KindAmp, "99 PV51 II Lead", "Peavey 5150 II", "highgain", "high gain", ""),
	}
	for _, tc := range []struct {
		name, model, harness, want string
	}{
		{"the brown sound", "LEAD MODERN", "EVH 5150-III Channel 2 (Brown Sound)", "99 PV51 II Crunch"},
		{"channel 3", "HI GAIN MODERN", "EVH 5150-III (Channel 3)", "99 PV51 II Lead"},
		{"a clean 5150", "CLEAN CLASSIC", "Peavey 5150 II Clean", "99 PV51 II Clean"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := NewIngredient("thr", KindAmp, tc.model, tc.harness, "", "", "")

			plan, err := Map([]Ingredient{source}, channels, "gigboard", []string{tc.model})
			if err != nil {
				t.Fatalf("Map: %v", err)
			}
			if got := plan.Matches[0].Target; got != tc.want {
				t.Errorf("target = %q, want the %q channel", got, tc.want)
			}
		})
	}
}

// TestWithoutAGainCharacterTheCatalogOrderDecides: a source that states no gain
// character has nothing to choose a channel by, so the target keeps its own order
// rather than claiming to know.
func TestWithoutAGainCharacterTheCatalogOrderDecides(t *testing.T) {
	channels := []Ingredient{
		NewIngredient("gigboard", KindAmp, "99 PV51 II Clean", "Peavey 5150 II", "clean", "clean", ""),
		NewIngredient("gigboard", KindAmp, "99 PV51 II Crunch", "Peavey 5150 II", "crunch", "crunch", ""),
	}
	source := Ingredient{Kind: KindAmp, Name: "5150 III"}

	plan, err := Map([]Ingredient{source}, channels, "gigboard", []string{"5150 III"})
	if err != nil {
		t.Fatalf("Map: %v", err)
	}
	if got := plan.Matches[0].Target; got != "99 PV51 II Clean" {
		t.Errorf("target = %q, want the catalog's first channel", got)
	}
}

// TestTheNearestChannelOfTwoCatalogsIsTheSameMake: two catalog entries can stand
// for one amplifier's drive channel - the Mooer carries both the Peavey 5150 and
// the EVH it derives from - and then the source's own make decides, not which
// entry the catalog lists first.
func TestTheNearestChannelOfTwoCatalogsIsTheSameMake(t *testing.T) {
	channels := []Ingredient{
		NewIngredient("ge150pro", KindAmp, "PV 5050 DS", "Peavey 5150", "high gain", "high gain", ""),
		NewIngredient("ge150pro", KindAmp, "EV 5050 DS", "EVH 5150", "high gain", "high gain", ""),
	}
	source := NewIngredient("thr", KindAmp, "LEAD MODERN", "EVH 5150-III Channel 2 (Brown Sound)", "", "", "")

	plan, err := Map([]Ingredient{source}, channels, "ge150pro", []string{"LEAD MODERN"})
	if err != nil {
		t.Fatalf("Map: %v", err)
	}
	if got := plan.Matches[0].Target; got != "EV 5050 DS" {
		t.Errorf("target = %q, want the EVH entry under an EVH-modeled amp", got)
	}
}
