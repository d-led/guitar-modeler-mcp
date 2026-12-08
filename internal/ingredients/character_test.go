package ingredients

import "testing"

// TestAHardwareClassIsReadFromWhicheverCatalogStatesIt: harvest leans on this
// tool's own catalogs as its knowledge base, so hardware a device does not tag
// can still be classed by the device that models it.
func TestAHardwareClassIsReadFromWhicheverCatalogStatesIt(t *testing.T) {
	character, ok := CharacterOf("Engl Powerball")

	if !ok {
		t.Fatal("the Gigboard models an Engl Powerball, so its class is known")
	}
	if character.Gain != "clean" {
		t.Errorf("the Powerball II's clean channel is classed clean, read %q", character.Gain)
	}
	if character.Model == "" {
		t.Error("the answer should name the model that states the class")
	}
}

// TestABrandAloneIsNoGainCharacter: one shared word is usually only the make, and
// a make is not a class, so hardware nobody documents stays unread.
func TestABrandAloneIsNoGainCharacter(t *testing.T) {
	if character, ok := CharacterOf("Marshall JMP50"); ok {
		t.Errorf("no catalog states a JMP50's class, read %q from %s", character.Gain, character.Model)
	}
}

// TestUnknownHardwareReadsNothing: a name no catalog knows gives no answer rather
// than the nearest class.
func TestUnknownHardwareReadsNothing(t *testing.T) {
	if character, ok := CharacterOf("Some Amp 9000"); ok {
		t.Errorf("nothing documents this amp, read %q from %s", character.Gain, character.Model)
	}
}
