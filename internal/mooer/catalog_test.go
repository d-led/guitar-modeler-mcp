package mooer

import "testing"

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
	if !sameItems(pro.Cabs[:len(classic.Cabs)], classic.Cabs) {
		t.Fatal("the Pro's factory cabinets should be the family's")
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

// TestTheProNamesItsImpulseResponseSlots: the manual keeps ten slots for the
// player's own impulse responses behind the factory cabinets, at CAB 27 to 36. A
// preset that selects one stores the slot, so the slot needs a name to be read
// back instead of reading as a cabinet nobody can name.
func TestTheProNamesItsImpulseResponseSlots(t *testing.T) {
	pro := ge150proModel(t)
	factory := uint8(len(mooerCabs))

	if got := pro.EffectName("cab", factory); got != "IR-1" {
		t.Fatalf("the Pro's first impulse-response slot is %q, want IR-1", got)
	}
	if got := pro.EffectName("cab", factory+irSlots-1); got != "IR-10" {
		t.Fatalf("the Pro's last impulse-response slot is %q, want IR-10", got)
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

// irSlots is how many impulse-response slots the family keeps behind the factory
// cabinets. They are storage rather than models, so they sit outside the manual's
// count of the effect types.
const irSlots = 10

// TestModuleCounts pins the manual's own counts: nine modules, 151 effect types
// (55 amplifiers, 26 cabinets, 8 FX, 20 drives, 3 noise gates, 4 EQs, 19
// modulation, 9 delays, 7 reverbs).
func TestModuleCounts(t *testing.T) {
	m := ge150proModel(t)
	total := len(m.Amps) + len(m.Cabs) - irSlots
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
