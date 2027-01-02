package nuxmk2

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/nux"
)

// The two MKII units write one payload and run one model list, so the catalog
// answers for both of them.
func TestBothMightyAmpUnitsShareOnePayload(t *testing.T) {
	models := Models()
	if len(models) != 2 {
		t.Fatalf("got %d units, want the Lite MKII and the 8BT MKII", len(models))
	}
	for _, m := range models {
		if !m.FileExchange {
			t.Errorf("%s exchanges no file", m.Display)
		}
		if got := m.QRID; got != qrIDLiteMk2 && got != qrID8BTMk2 {
			t.Errorf("%s carries QR id 0x%02X, want 0x13 or 0x14", m.Display, got)
		}
	}
	lite, ok := ModelByName("NUX Mighty Lite MKII")
	if !ok || lite.QRID != qrIDLiteMk2 {
		t.Errorf("the Lite MKII is not addressable by its display name: %+v", lite)
	}
	eightBT, ok := ModelByName("mighty8btmk2")
	if !ok || eightBT.QRID != qrID8BTMk2 {
		t.Errorf("the 8BT MKII is not addressable by its id: %+v", eightBT)
	}
}

// The MKII units run the shared Mighty amplifier and cabinet models.
func TestTheMKIIRunsTheSharedMightyModels(t *testing.T) {
	if got, want := len(Amps()), len(nux.Amps()); got != want {
		t.Errorf("the MKII runs %d amps, the shared Mighty list has %d", got, want)
	}
	if got, want := len(Cabs()), len(nux.Cabs()); got != want {
		t.Errorf("the MKII runs %d cabs, the shared Mighty list has %d", got, want)
	}
	for _, head := range []string{HeadAmp, HeadCab} {
		for _, e := range Effects(head) {
			shared, ok := nux.EffectByName(e.Name)
			if !ok {
				t.Errorf("the MKII %s %q is not on the shared Mighty list", head, e.Name)
				continue
			}
			if InspiredBy(e) != nux.InspiredBy(shared) {
				t.Errorf("%q names %q on the MKII, %q on the Plug Pro",
					e.Name, InspiredBy(e), nux.InspiredBy(shared))
			}
		}
	}
}

// The unit's own effect heads carry the models its preset creates, in the
// order the preset lists them.
func TestTheOwnEffectHeadsCarryTheUnitsModels(t *testing.T) {
	cases := []struct {
		head  string
		first string
		last  string
		count int
	}{
		{HeadEFX, "Distortion+", "PH 100", 19},
		{HeadMod, "CE-1", "SCH-1", 11},
		{HeadDelay, "Analog", "Phi Delay", 5},
		{HeadReverb, "Room", "Damp", 5},
	}
	for _, c := range cases {
		got := Effects(c.head)
		if len(got) != c.count {
			t.Errorf("the %s head carries %d models, want %d", c.head, len(got), c.count)
			continue
		}
		if got[0].Name != c.first || got[len(got)-1].Name != c.last {
			t.Errorf("the %s head runs %q..%q, want %q..%q",
				c.head, got[0].Name, got[len(got)-1].Name, c.first, c.last)
		}
	}
}

// An effect the Plug Pro also runs names the same gear on both units, and the
// two effects the MKII list spells differently still find their model.
func TestAnEffectCarriesTheHardwareTheMightyCatalogNames(t *testing.T) {
	cases := map[string]string{
		HeadEFX + "/T Screamer": "Ibanez TS9",
		HeadMod + "/Phase 100":  "MXR Phase 100",
		HeadEFX + "/PH 100":     "MXR Phase 100",
		HeadDelay + "/Digital":  "Boss DD-7",
	}
	for key, want := range cases {
		head, name, _ := splitModelKey(key)
		e, ok := EffectOn(head, indexOf(t, head, name))
		if !ok {
			t.Errorf("%s: no model %q", hint(head), name)
			continue
		}
		if got := InspiredBy(e); got != want {
			t.Errorf("%s names %q, want %q", name, got, want)
		}
	}
}

// A model the Plug Pro runs keeps the other names its hardware goes by.
func TestASharedEffectKeepsTheOtherNamesOfItsHardware(t *testing.T) {
	e, ok := EffectByName("T Screamer")
	if !ok {
		t.Fatal("the MKII does not run the T Screamer")
	}
	if len(Aliases(e)) == 0 {
		t.Error("the T Screamer carries no alias, though the Mighty catalog names one")
	}
}

// The chain is fixed: the seven blocks run in the order the unit's preset
// declares them, and a payload cannot reorder it.
func TestTheChainIsTheUnitsOwnBlockOrder(t *testing.T) {
	want := []string{HeadGate, HeadEFX, HeadAmp, HeadCab, HeadMod, HeadDelay, HeadReverb}
	got := Heads()
	if len(got) != len(want) {
		t.Fatalf("the MKII has %d heads, want %d", len(got), len(want))
	}
	for i, h := range got {
		if h.Key != want[i] {
			t.Errorf("block %d is the %s head, want the %s head", i, h.Key, want[i])
		}
	}
	if len(New().Chain()) != len(want) {
		t.Errorf("a blank preset carries a %d-block chain, want %d", len(New().Chain()), len(want))
	}
}

// splitModelKey splits a "head/name" test key.
func splitModelKey(key string) (head, name string, _ error) {
	for i := 0; i < len(key); i++ {
		if key[i] == '/' {
			return key[:i], key[i+1:], nil
		}
	}
	return "", key, nil
}

// indexOf is the wire index of a model on a head.
func indexOf(t *testing.T, head, name string) int {
	t.Helper()
	for _, e := range Effects(head) {
		if e.Name == name {
			return e.Index
		}
	}
	t.Fatalf("%s: no model %q", hint(head), name)
	return 0
}

// hint names a head for a failure message.
func hint(head string) string { return "the " + head + " head" }
