package ingredients

import "testing"

// TestAHardwareClassIsReadFromWhicheverCatalogStatesIt: harvest leans on this
// tool's own catalogs as its knowledge base, so hardware a device does not tag
// can still be classed by the device that models it.
func TestAHardwareClassIsReadFromWhicheverCatalogStatesIt(t *testing.T) {
	cases := []struct{ hardware, class string }{
		{"Fender '65 Twin Reverb", "clean"},
		// The Powerball's lead channel is classed by the GP-200's manual, which
		// names it Hi Gain; no other catalog states that channel at all.
		{"ENGL\u00ae Powerball II E645/2 (CH4)", "highgain"},
	}
	for _, c := range cases {
		character, ok := CharacterOf(c.hardware)
		if !ok {
			t.Errorf("no catalog classes %s", c.hardware)
			continue
		}
		if character.Gain != c.class {
			t.Errorf("%s is classed %q, read %q from %s", c.hardware, c.class, character.Gain, character.Model)
		}
		if character.Model == "" {
			t.Errorf("the answer for %s should name the model that states the class", c.hardware)
		}
	}
}

// TestABrandAloneIsNoGainCharacter: one shared word is usually only the make, and
// a make is not a class, so hardware nobody documents stays unread.
func TestABrandAloneIsNoGainCharacter(t *testing.T) {
	if character, ok := CharacterOf("Fender Roc Pro 1000"); ok {
		t.Errorf("no catalog states a Roc Pro's class, read %q from %s", character.Gain, character.Model)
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

// TestAMakeIsNotAClass: the Lone Star's clean channel and its drive channel
// share every word but the channel, so one must never be classed as the other.
func TestAMakeIsNotAClass(t *testing.T) {
	if character, ok := CharacterOf("L-Star CL Mesa/Boogie® Lone Star™ (Clean)"); ok && character.Gain != "clean" {
		t.Errorf("the description says clean, read %q", character.Gain)
	}
	character, ok := CharacterOf("L-Star OD Mesa/Boogie Lone Star")
	if !ok {
		t.Fatal("the GP-200 models the Lone Star's drive channel")
	}
	if character.Gain == "clean" {
		t.Errorf("the drive channel read the clean channel's class from %s", character.Model)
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

// TestAModelsOwnNameIsTheStrongestIdentity: a hardware string that begins with a
// catalog model's own name is that model. The two-shared-words rule is there to
// stop a brand being taken for a class; it must not make a model unreadable from
// its own catalog row, which is the one answer that needs no inference at all.
func TestAModelsOwnNameIsTheStrongestIdentity(t *testing.T) {
	for _, name := range []string{"Foxy 30N", "UK 45JP", "Knights CL+", "Mess4 LD 3", "Dizz VH+ S"} {
		character, ok := CharacterOf(name)
		if !ok {
			t.Errorf("%s is in the GP-200 catalog, so its class is known", name)
			continue
		}
		if character.Model != name {
			t.Errorf("%s read the class from %s, want its own row", name, character.Model)
		}
	}
}
