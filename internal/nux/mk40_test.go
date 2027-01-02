package nux

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

// The Mighty 40 MKII is a guitar combo: it runs the shared amplifier list up to
// the slot where the Plug Pro keeps its bass and acoustic models, and names
// three amplifiers of its own there.
func TestTheMighty40RunsItsOwnAmplifierList(t *testing.T) {
	amps := Mighty40.Effects(HeadAmp)
	if len(amps) != 28 {
		t.Fatalf("the Mighty 40 runs %d amps, want 28", len(amps))
	}
	for i, e := range amps {
		if e.Index != i+1 {
			t.Errorf("amp %d is %q at wire index %d, want %d", i, e.Name, e.Index, i+1)
		}
	}
	for _, want := range []struct {
		index int
		name  string
	}{{4, "Tweedy"}, {12, "Brit 800"}, {26, "Vivo"}, {27, "Princeton"}, {28, "L Star"}} {
		e, ok := Mighty40.EffectOn(HeadAmp, want.index)
		if !ok || e.Name != want.name {
			t.Errorf("amp index %d = %q (ok=%v), want %s", want.index, e.Name, ok, want.name)
		}
	}
	// the slots the Plug Pro fills with bass and acoustic amps are someone
	// else's on this unit
	if e, _ := Mighty40.EffectOn(HeadAmp, 26); e.Name == "AGL" {
		t.Error("the Mighty 40 runs the Plug Pro's bass amp where its own Vivo sits")
	}
}

// The unit has no cabinet models — the cabinet simulation is a switch — and
// its modulation, delay and reverb lists are shorter than the Plug Pro's.
func TestTheMighty40RunsShorterEffectLists(t *testing.T) {
	if got := Mighty40.Effects(HeadCab); len(got) != 0 {
		t.Errorf("the Mighty 40 has %d cabinet models, want none", len(got))
	}
	if got := Mighty40.Effects(HeadMod); len(got) != 11 {
		t.Errorf("the Mighty 40 has %d modulation models, want 11", len(got))
	}
	// delay and reverb drop the Plug Pro's fifth entry, so the sixth moves up
	for _, c := range []struct {
		head  string
		index int
		name  string
	}{
		{HeadDelay, 5, "Phi Delay"},
		{HeadDelay, 6, ""},
		{HeadReverb, 5, "Damp"},
		{HeadReverb, 6, ""},
	} {
		e, ok := Mighty40.EffectOn(c.head, c.index)
		if c.name == "" {
			if ok {
				t.Errorf("%s index %d = %q, want nothing: the list is shorter", c.head, c.index, e.Name)
			}
			continue
		}
		if !ok || e.Name != c.name {
			t.Errorf("%s index %d = %q (ok=%v), want %s", c.head, c.index, e.Name, ok, c.name)
		}
	}
}

// A model of the shared list keeps the wire index it has on the Plug Pro up to
// the point where the unit drops an entry, so a preset the two exchange reads
// the same.
func TestASharedModelKeepsThePlugProWireIndex(t *testing.T) {
	for _, head := range []string{HeadAmp, HeadComp, HeadEFX, HeadMod, HeadEQ, HeadGate} {
		for _, mine := range Mighty40.Effects(head) {
			if head == HeadAmp && mine.Index > 25 {
				continue // the unit's own three amplifiers
			}
			theirs, ok := EffectOn(head, mine.Index)
			if !ok || theirs.Name != mine.Name {
				t.Errorf("%s index %d: the Mighty 40 says %q, the Plug Pro %q (ok=%v)",
					head, mine.Index, mine.Name, theirs.Name, ok)
			}
		}
	}
}

// A preset is written as the nux://MightyAmp: link the unit's app scans, stamped
// with the unit's own id.
func TestAMighty40PresetRoundTripsThroughItsQRCode(t *testing.T) {
	p := New()
	p.Heads[headIndex(t, HeadAmp)] = HeadState{Model: 4, On: true}
	p.Name = "Hotel Calif" // a QR link carries the name's first 13 characters
	amp, _ := Mighty40.EffectOn(HeadAmp, 4)
	p.SetByte(amp.Params[0].Slot, 55)

	m, ok := ModelByName("mighty40mk2")
	if !ok {
		t.Fatal("the Mighty 40 MKII is not in the unit registry")
	}
	text := QRText(m, p)
	if !strings.HasPrefix(text, QRPrefix) {
		t.Fatalf("the link is %q, want it to start with %s", text, QRPrefix)
	}

	back, unit, err := ParseQR(text)
	if err != nil {
		t.Fatalf("ParseQR: %v", err)
	}
	if unit.Name != m.Name {
		t.Errorf("the link names %s, want %s", unit.Name, m.Name)
	}
	if back.Name != p.Name || back.Heads != p.Heads {
		t.Errorf("the preset came back as %q %+v, wrote %q %+v", back.Name, back.Heads, p.Name, p.Heads)
	}

	assertLinkFrame(t, text)
}

// assertLinkFrame checks the bytes a MightyAmp link carries: the 40's own unit
// id, the format version, and the 113-byte payload behind them.
func assertLinkFrame(t *testing.T, text string) {
	raw, err := decodeLink(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != 2+patchSlice || raw[0] != qrID40 || raw[1] != QRVersion {
		t.Errorf("the link carries %d bytes, id %d version %d; want %d bytes, id %d version %d",
			len(raw), raw[0], raw[1], 2+patchSlice, qrID40, QRVersion)
	}
}

// decodeLink returns the bytes a MightyAmp link carries after its prefix.
func decodeLink(text string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(text, QRPrefix))
	if err != nil {
		return nil, fmt.Errorf("the link payload is not base64: %w", err)
	}
	return raw, nil
}

// A link of a unit this tool does not know is refused, not read as someone
// else's preset.
func TestALinkOfAnotherUnitIsRefused(t *testing.T) {
	text := QRPrefix + base64.StdEncoding.EncodeToString(append([]byte{99, QRVersion}, make([]byte, patchSlice)...))
	if _, _, err := ParseQR(text); err == nil {
		t.Fatal("a link naming unit 99 was read as a Mighty preset")
	}
}

// headIndex is a head's byte offset.
func headIndex(t *testing.T, head string) int {
	t.Helper()
	h, ok := HeadByKey(head)
	if !ok {
		t.Fatalf("no %s head", head)
	}
	return h.Index
}
