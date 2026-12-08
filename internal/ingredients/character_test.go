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

// TestACabinetClassIsReadFromWhicheverCatalogStatesIt: a cabinet whose own
// catalog states no configuration still carries its speakers, because another
// device models the same cabinet and says what it is.
func TestACabinetClassIsReadFromWhicheverCatalogStatesIt(t *testing.T) {
	cabinet, ok := CabinetClassOf("Fender® '65 Twin Reverb")

	if !ok {
		t.Fatal("a Gigboard cabinet stands for the Fender Twin and states its speakers")
	}
	if cabinet.Class != "2x12" {
		t.Errorf("a '65 Twin Reverb is a 2x12 combo, read %q", cabinet.Class)
	}
}

// TestAnUnknownCabinetStatesNoSize: a name no catalog states gives no answer.
func TestAnUnknownCabinetStatesNoSize(t *testing.T) {
	if cabinet, ok := CabinetClassOf("Homebuilt 1x12 Pine Box"); ok {
		t.Errorf("nothing documents this cabinet, read %q from %s", cabinet.Class, cabinet.Model)
	}
}

// TestAMakeIsNotAClass: the Lone Star's clean channel and a Mark's drive channel
// share only the make, so one must not be classed as the other.
func TestAMakeIsNotAClass(t *testing.T) {
	if character, ok := CharacterOf("L-Star CL Mesa/Boogie® Lone Star™ (Clean)"); ok && character.Gain != "clean" {
		t.Errorf("the description says clean, read %q", character.Gain)
	}
	if character, ok := CharacterOf("L-Star OD Mesa/Boogie Lone Star"); ok {
		t.Errorf("only the make is shared with a Mark, read %q from %s", character.Gain, character.Model)
	}
}

// TestAModelsOwnWordsAreReadFirst: a description that names its own channel needs
// no cross-catalog reading at all.
func TestAModelsOwnWordsAreReadFirst(t *testing.T) {
	character, ok := CharacterOf("Mess DualM Mesa/Boogie Dual Rectifier (Modern Hi Gain)")

	if !ok {
		t.Fatal("the description says high gain")
	}
	if character.Gain != "highgain" {
		t.Errorf("read %q", character.Gain)
	}
}
