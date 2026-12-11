package mooer

import (
	"fmt"
	"testing"
)

// ge150proModel returns the GE150 Pro, whose .mo record layout was
// reverse-engineered from the device's own exports.
func ge150proModel(t *testing.T) Model {
	t.Helper()
	m, ok := ModelByName("ge150pro")
	if !ok {
		t.Fatal("ge150pro not registered")
	}
	return m
}

// TestTheGE150ProCarriesTheFamilysModels: the GE150 Pro / Pro Li manual's annex
// prints the same 55 amplifiers, 26 cabinets and 151 effects as the GE150 and the
// GE150 Max, so the three units share one set of tables and only the .mo layout
// differs. The tables this build carried for the Pro named a "Brit 800" where the
// device says J800 and counted 13 FX types where the manual counts 8.
func TestTheGE150ProCarriesTheFamilysModels(t *testing.T) {
	pro := ge150proModel(t)
	classic, ok := ModelByName("ge150")
	if !ok {
		t.Fatal("the classic GE150 should be registered")
	}

	if !sameItems(pro.Amps, classic.Amps) {
		t.Fatal("the Pro should list the family's amplifiers")
	}
	if !sameItems(pro.Cabs[:len(mooerCabs)], mooerCabs) {
		t.Fatal("the Pro's factory cabinets should be the family's")
	}
	if !sameItems(classic.Cabs[:len(mooerCabs)], mooerCabs) {
		t.Fatal("the GE150's factory cabinets should be the family's")
	}

	// The manual's slot 1 is the Fender Deluxe and slot 7 the JCM800.
	if got := pro.EffectName("amp", 0); got != "65 US DLX" {
		t.Fatalf("amp[0] = %q, want the manual's first model", got)
	}
	if index, ok := pro.AmpIndex("J800"); !ok || index != 6 {
		t.Fatalf("AmpIndex(800) = %d, %v; want the JCM800 at slot 7", index, ok)
	}
	if got := pro.EffectName("cab", 5); got != "1960 412" {
		t.Fatalf("cab[5] = %q, want the Marshall cabinet", got)
	}
	if got := pro.EffectName("amp", 200); got != "" {
		t.Fatalf("amp[200] = %q, want empty", got)
	}
}

// TestTheFamilyNamesItsImpulseResponseSlots: each unit's manual offers a number of
// slots for the player's own impulse responses behind its factory cabinets - ten
// on the GE200 and the GE150 Pro / Pro Li (CAB 27 to 36), 26 on the classic
// GE150, twenty on the GE100 Pro (positions 68 to 87). A preset stores a slot's
// index, so each slot needs a name to be read back.
func TestTheFamilyNamesItsImpulseResponseSlots(t *testing.T) {
	for _, tc := range []struct {
		device  string
		factory uint8
		slots   uint8
	}{
		{"ge200", uint8(len(mooerCabs)), 10},
		{"ge150pro", uint8(len(mooerCabs)), 10},
		{"ge150", uint8(len(mooerCabs)), 26},
		{"ge100pro", uint8(len(ge100ProCabNames)), 20},
	} {
		m, ok := ModelByName(tc.device)
		if !ok {
			t.Fatalf("%s not registered", tc.device)
		}
		if got := m.EffectName("cab", tc.factory); got != "IR-1" {
			t.Errorf("%s: first impulse-response slot is %q, want IR-1", tc.device, got)
		}
		last := tc.factory + tc.slots - 1
		if want := fmt.Sprintf("IR-%d", tc.slots); m.EffectName("cab", last) != want {
			t.Errorf("%s: last impulse-response slot is %q, want %s",
				tc.device, m.EffectName("cab", last), want)
		}
		if got := m.EffectName("cab", last+1); got != "" {
			t.Errorf("%s: cabinet %d is %q, want no slot after the last one",
				tc.device, last+1, got)
		}
	}
}

func TestEffectNameForFixedModules(t *testing.T) {
	m := ge150proModel(t)
	if got := m.EffectName("ns", 0); got != "NOISE KILLER" {
		t.Fatalf("ns = %q, want the first noise gate", got)
	}
	if got := m.EffectName("eq", 0); got != "MOOER G" {
		t.Fatalf("eq = %q, want the first EQ model", got)
	}
}

func TestEffectIndexRoundTrip(t *testing.T) {
	m := ge150proModel(t)
	for _, tc := range []struct {
		module string
		name   string
		want   uint8
	}{
		{"od", "808", 1},
		{"delay", "MOD", 4},
		{"reverb", "HALL", 1},
		{"mod", "PHASER", 0},
	} {
		index, ok := m.EffectIndex(tc.module, tc.name)
		if !ok {
			t.Fatalf("EffectIndex(%q, %q) not found", tc.module, tc.name)
		}
		if index != tc.want {
			t.Fatalf("EffectIndex(%q, %q) = %d, want %d", tc.module, tc.name, index, tc.want)
		}
		if got := m.EffectName(tc.module, index); got != tc.name {
			t.Fatalf("EffectName(%q, %d) = %q, want %q", tc.module, index, got, tc.name)
		}
	}
}

func TestAmpAndCabIndex(t *testing.T) {
	m := ge150proModel(t)
	if index, ok := m.AmpIndex("UK 30 CL"); !ok || index != 32 {
		t.Fatalf("AmpIndex(UK30 CL) = %d, %v; want the AC30 clean at slot 33", index, ok)
	}
	if index, ok := m.CabIndex("UK 212"); !ok || index != 16 {
		t.Fatalf("CabIndex(UK 212) = %d, %v; want the AC30 cabinet at slot 17", index, ok)
	}
	if _, ok := m.AmpIndex("Not An Amp"); ok {
		t.Fatal("AmpIndex found a name that does not exist")
	}
}

// TestModuleCounts pins the manual's own counts: nine modules, 151 effect types
// (55 amplifiers, 26 cabinets, 8 FX, 20 drives, 3 noise gates, 4 EQs, 19
// modulation, 9 delays, 7 reverbs).
func TestModuleCounts(t *testing.T) {
	m := ge150proModel(t)
	// The manual counts models: the 26 factory cabinets, not the impulse-response
	// slots behind them, which are storage.
	total := len(m.Amps) + len(mooerCabs)
	for _, items := range m.Effects {
		total += len(items)
	}
	if total != 151 {
		t.Fatalf("the models add up to %d effect types, want the manual's 151", total)
	}
	for module, want := range map[string]int{
		"fx": 8, "od": 20, "ns": 3, "eq": 4, "mod": 19, "delay": 9, "reverb": 7,
	} {
		if got := len(m.Effects[module]); got != want {
			t.Fatalf("Effects[%q] has %d entries, want %d", module, got, want)
		}
	}
}

// sameItems reports whether two model lists hold the same names in the same order.
func sameItems(a, b []Item) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
