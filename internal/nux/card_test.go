package nux

import (
	"strings"
	"testing"
)

// cardPreset is a preset with the three blocks a solo tone runs, set the way
// the encoder writes them.
func cardPreset(t *testing.T) Preset {
	t.Helper()
	p := New()
	p.Name = "Hotel Calif"
	p.SetByte(MasterSlot, LevelUnity)
	p.Heads[headIndex(t, HeadAmp)] = HeadState{Model: 4, On: true}    // Tweedy
	p.Heads[headIndex(t, HeadComp)] = HeadState{Model: 1, On: true}   // Rose Comp
	p.Heads[headIndex(t, HeadReverb)] = HeadState{Model: 1, On: true} // Room
	return p
}

// The card lists the blocks the chain runs, each with the model its head names
// and the hardware that model stands for.
func TestTheCardNamesTheBlocksTheChainRuns(t *testing.T) {
	p := cardPreset(t)

	modules := Describe(Mighty, p)

	amp := moduleNamed(t, modules, "AMP")
	if amp.Effect != "Tweedy" || !amp.Enabled {
		t.Fatalf("the AMP block reads %q on=%v, want Tweedy switched on", amp.Effect, amp.Enabled)
	}
	if amp.InspiredBy == "" {
		t.Error("the amp block names no hardware, so the card cannot say what it stands for")
	}
	if gate := moduleNamed(t, modules, "NG"); gate.Enabled {
		t.Errorf("the noise gate reads on=%v, want it bypassed as the payload holds it", gate.Enabled)
	}
}

// A unit that has no cabinet block does not get one printed: the Mighty 40 has
// no cabinet model at all, so the chain the payload carries has no such step.
func TestTheCardLeavesOutABlockTheUnitDoesNotHave(t *testing.T) {
	p := cardPreset(t)

	// the shared catalog has a cabinet head
	if _, err := moduleIn(Describe(Mighty, p), "CAB"); err != nil {
		t.Fatalf("the Plug Pro's catalog should carry a cab block: %v", err)
	}

	// the Mighty 40 has none
	if _, err := moduleIn(Describe(Mighty40, p), "CAB"); err == nil {
		t.Fatal("the Mighty 40 has no cabinet model, so its card must not print a cab block")
	}
}

// A knob the model measures in a unit is printed in that unit, not as the
// stored position.
func TestTheCardPrintsAKnobsOwnUnit(t *testing.T) {
	// given an EQ band and an echo time, at known stored positions
	eq := EffectOn2(t, "eq", 1)
	band := eq.Params[0]
	p := New()
	p.SetByte(band.Slot, 50)

	// then the card reads the band in decibels, and the delay's time in ms
	if got := knobText(band, p.Byte(band.Slot)); !strings.HasSuffix(got, "dB") {
		t.Errorf("the EQ band prints %q, want decibels", got)
	}
	delay := EffectOn2(t, "delay", 1)
	time := paramNamed(t, delay, "Rate")
	if got := knobText(time, 40); !strings.HasSuffix(got, "ms") {
		t.Errorf("the delay time prints %q, want milliseconds", got)
	}
}

// The card is a page a player can print: the title, the chain and every block.
func TestTheCardIsAWholePage(t *testing.T) {
	p := cardPreset(t)

	html := SetupCardHTML(Mighty40, mustModel(t, "mighty40mk2"), p, "neck pickup")

	for _, want := range []string{
		"<!doctype html>",
		"Hotel Calif",
		"Mighty 40 MKII",
		"Tweedy",
		"Rose Comp",
		"Room",
		"Patch level 50",
		"neck pickup",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the card does not hold %q", want)
		}
	}
	if strings.Contains(html, "CAB") {
		t.Error("the card printed a cabinet block for a unit that has none")
	}
}

// moduleNamed returns the module called name.
func moduleNamed(t *testing.T, modules []CardModule, name string) CardModule {
	t.Helper()
	m, err := moduleIn(modules, name)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func moduleIn(modules []CardModule, name string) (CardModule, error) {
	for _, m := range modules {
		if m.Module == name {
			return m, nil
		}
	}
	return CardModule{}, errNoModule{name: name}
}

type errNoModule struct{ name string }

func (e errNoModule) Error() string { return "no " + e.name + " block in the chain" }

// paramNamed returns the knob called name on a model.
func paramNamed(t *testing.T, e Effect, name string) ParamDef {
	t.Helper()
	for _, def := range e.Params {
		if def.Name == name {
			return def
		}
	}
	t.Fatalf("%s has no knob %q", e.Name, name)
	return ParamDef{}
}

// EffectOn2 looks a model up on a head of the shared catalog.
func EffectOn2(t *testing.T, head string, index int) Effect {
	t.Helper()
	e, ok := Mighty.EffectOn(head, index)
	if !ok {
		t.Fatalf("no model at %s index %d", head, index)
	}
	return e
}

func mustModel(t *testing.T, name string) Model {
	t.Helper()
	m, ok := ModelByName(name)
	if !ok {
		t.Fatalf("no unit %q", name)
	}
	return m
}

// A card printed for a unit the MightyAmp app takes a QR link for carries the
// preset itself: the link text and the code the app scans.
func TestTheCardCarriesThePresetAsAScannableCode(t *testing.T) {
	p := cardPreset(t)
	unit := mustModel(t, "mightyplugpro")

	html := SetupCardHTML(Mighty, unit, p, "")

	link := QRText(unit, p)
	if !strings.Contains(html, link) {
		t.Errorf("the card does not carry the preset's link %q", link)
	}
	if !strings.Contains(html, "<svg") {
		t.Error("the card carries no QR code for the preset")
	}
	if !strings.HasPrefix(link, QRPrefix) {
		t.Errorf("the link is %q, want the %s prefix", link, QRPrefix)
	}
}

// A unit whose QR id no source names gets no code: a code stamped with another
// unit's id is refused by the app, and a card that lied would be worse than a
// card without one.
func TestAUnitWithoutAQRIDGetsNoCode(t *testing.T) {
	p := cardPreset(t)

	html := SetupCardHTML(Mighty, Model{Name: "anonymous", Display: "Anonymous"}, p, "")

	if strings.Contains(html, QRPrefix) || strings.Contains(html, "<svg") {
		t.Error("a unit with no QR id must not print a QR code")
	}
}
