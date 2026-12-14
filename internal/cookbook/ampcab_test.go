package cookbook

import "testing"

// TestACabinetOfTheAmpsMakeGoesWithIt: a draft's amp names the hardware it stands
// for, so the cabinet that names the same make is the speaker it was played
// through. Picking the catalog's first cabinet instead gave a Fender-modeled amp
// whatever the list happened to start with.
func TestACabinetOfTheAmpsMakeGoesWithIt(t *testing.T) {
	fenderAmp := NewIngredient("gigboard", KindAmp, "67 Black Duo", "Fender Twin Reverb", "clean", "clean", "")
	cabinets := []Ingredient{
		NewIngredient("gigboard", KindCab, "2x12 AC Blue", "Vox AC30", KindCab, "", ""),
		NewIngredient("gigboard", KindCab, "1x8 Custom", "Fender Champ Combo Speaker", KindCab, "", ""),
	}

	chosen, ok := CabOfTheAmpMake(fenderAmp, cabinets)
	if !ok {
		t.Fatalf("no cabinet chosen for %q (%s), want the Fender", fenderAmp.Name, fenderAmp.Ref)
	}
	if chosen.Name != "1x8 Custom" {
		t.Errorf("cabinet = %q, want the one that names the amp's make", chosen.Name)
	}
}

// TestTheNearestCabinetOfThatMakeWins: two cabinets of the amp's make are not the
// same speaker. The one sharing the amp's own model words is nearer than the one
// that shares only the make.
func TestTheNearestCabinetOfThatMakeWins(t *testing.T) {
	twin := NewIngredient("gigboard", KindAmp, "67 Black Duo", "Fender Twin Reverb", "clean", "clean", "")
	cabinets := []Ingredient{
		NewIngredient("gigboard", KindCab, "1x8 Custom", "Fender Champ Combo Speaker", KindCab, "", ""),
		NewIngredient("gigboard", KindCab, "2x12 Black Panel Duo", "Fender 67 Blackface Twin Reverb", KindCab, "", ""),
	}

	chosen, ok := CabOfTheAmpMake(twin, cabinets)
	if !ok {
		t.Fatal("no cabinet chosen, want the Twin's own cabinet")
	}
	if chosen.Name != "2x12 Black Panel Duo" {
		t.Errorf("cabinet = %q, want the one that stands for the same amp", chosen.Name)
	}
}

// TestAVoicingNameIsNotAMake: the THR calls its cabinets by voicing, so nothing
// in its list says whose speaker is in the box. "American" is not the word
// "Fender", and a draft that read it as one would be inventing the pairing.
func TestAVoicingNameIsNotAMake(t *testing.T) {
	fenderAmp := NewIngredient("thr", KindAmp, "CLEAN CLASSIC", "Fender Twin Reverb", "clean", "clean", "")
	cabinets := []Ingredient{
		NewIngredient("thr", KindCab, "American 2x12", "", KindCab, "", ""),
		NewIngredient("thr", KindCab, "British 4x12", "", KindCab, "", ""),
	}

	if chosen, ok := CabOfTheAmpMake(fenderAmp, cabinets); ok {
		t.Errorf("cabinet = %q, want no answer: the catalog states no make", chosen.Name)
	}
}

// TestACabinetOfAnotherMakeIsNoAnswer: a catalog that names makes, none of which
// the amp names, leaves the draft to its own order rather than to an unrelated
// speaker.
func TestACabinetOfAnotherMakeIsNoAnswer(t *testing.T) {
	voxAmp := NewIngredient("gigboard", KindAmp, "AC 30", "Vox AC30", "clean", "clean", "")
	cabinets := []Ingredient{
		NewIngredient("gigboard", KindCab, "2x12 B30", "Bogner", KindCab, "", ""),
	}

	if chosen, ok := CabOfTheAmpMake(voxAmp, cabinets); ok {
		t.Errorf("cabinet = %q, want no answer: no cabinet names the amp's make", chosen.Name)
	}
}
