package mooer

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func mustReadGE200Clean(t *testing.T) Preset {
	t.Helper()
	m, _ := ModelByName("ge200")
	p, err := UnmarshalMOFor(m, readFixture(t, "ge200-clean.mo"))
	if err != nil {
		t.Fatalf("UnmarshalMOFor: %v", err)
	}
	return p
}

func TestGE200ReadsRealExportName(t *testing.T) {
	if p := mustReadGE200Clean(t); p.Name != "ANTO CLEAN" {
		t.Fatalf("name = %q, want ANTO CLEAN", p.Name)
	}
}

func TestGE200ReadsRealExportAmp(t *testing.T) {
	want := Amp{Enabled: true, Type: 11, Gain: 37, Bass: 63, Mid: 80, Treble: 70, Presence: 60, Master: 80}
	if p := mustReadGE200Clean(t); p.Amp != want {
		t.Fatalf("amp = %+v, want %+v", p.Amp, want)
	}
}

func TestGE200ReadsRealExportCab(t *testing.T) {
	want := Cab{Enabled: true, Type: 7, Mic: 0, Center: 5, Distance: 40, Tube: 3}
	if p := mustReadGE200Clean(t); p.Cab != want {
		t.Fatalf("cab = %+v, want %+v", p.Cab, want)
	}
}

func TestGE200ReadsRealExportOffDrive(t *testing.T) {
	if p := mustReadGE200Clean(t); p.Drive.Enabled {
		t.Fatal("drive should be off in this preset")
	}
}

func TestGE200ReadsRealExportDelay(t *testing.T) {
	p := mustReadGE200Clean(t)
	if !p.Delay.Enabled || p.Delay.TimeMS != 500 || p.Delay.Feedback != 20 {
		t.Fatalf("delay = %+v, want on, 500 ms, feedback 20", p.Delay)
	}
}

// TestGE200ReadsTheNoteDivisionNotTheTwoHeadDivision: the delay record is
// [type, switch, level, feedback, placeholder, note division, threshold, second
// division]. Two real exports carry 1/4 and 1/8 in the division byte while their
// last byte - the two-head delay's second division - keeps the same default;
// reading the division off the last byte would report one value for both.
func TestGE200ReadsTheNoteDivisionNotTheTwoHeadDivision(t *testing.T) {
	m, _ := ModelByName("ge200")
	for _, tc := range []struct {
		file string
		want uint8
	}{
		{"ge200-clean.mo", 1},
		{"ge200-lead.mo", 4},
	} {
		p, err := UnmarshalMOFor(m, readFixture(t, tc.file))
		if err != nil {
			t.Fatalf("%s: %v", tc.file, err)
		}
		if p.Delay.Subdivision != tc.want {
			t.Errorf("%s: note division = %d, want the stored %d", tc.file, p.Delay.Subdivision, tc.want)
		}
	}
}

// TestGE200WritesTheDelayRecordInTheDeviceOrder: writing the model's knobs into
// the wrong bytes changes a knob nobody asked to change. After type and switch the
// six bytes are level, feedback, a placeholder, the note division, the dynamic
// delay's threshold and the two-head delay's second division.
func TestGE200WritesTheDelayRecordInTheDeviceOrder(t *testing.T) {
	m, _ := ModelByName("ge200")
	p := New()
	p.Delay = Delay{Enabled: true, Type: delayDynamic, Level: 51, Feedback: 22, TimeMS: 450, Subdivision: 6, Param5: 33, Param6: 44}

	raw := MarshalMOFor(m, p)
	off, _ := ge200ModuleOff("delay")
	want := []uint8{delayDynamic + 1, 1, 51, 22, 0, 6, 33, 44}
	if got := raw[off : off+ge200ModuleSize]; !bytes.Equal(got, want) {
		t.Fatalf("delay record = %v, want %v", got, want)
	}
	if got := binary.LittleEndian.Uint16(raw[ge200DelayBOff:]); got != 0 {
		t.Fatalf("a model without a second head leaves 0x360 at %d, want 0", got)
	}
}

// TestGE200WritesTheTwoHeadsSecondTime: the second head's time is no module byte - the
// device keeps it in the wide field at 0x360 - so a preset written for the two-head
// delay carries it there, and a preset read back has both times.
func TestGE200WritesTheTwoHeadsSecondTime(t *testing.T) {
	m, _ := ModelByName("ge200")
	p := New()
	p.Delay = Delay{Enabled: true, Type: delayTwoHead, Level: 50, Feedback: 20,
		TimeMS: 350, TimeBMS: 640, Subdivision: 1, Param6: 2}

	raw := MarshalMOFor(m, p)
	if got := binary.LittleEndian.Uint16(raw[ge200DelayBOff:]); got != 640 {
		t.Fatalf("second head's time = %d at 0x360, want 640", got)
	}
	back, err := UnmarshalMOFor(m, raw)
	if err != nil {
		t.Fatalf("UnmarshalMOFor: %v", err)
	}
	if back.Delay.TimeMS != 350 || back.Delay.TimeBMS != 640 {
		t.Fatalf("times = %d and %d, want 350 and 640", back.Delay.TimeMS, back.Delay.TimeBMS)
	}
}

func TestGE200ReadsRealExportReverb(t *testing.T) {
	if p := mustReadGE200Clean(t); !p.Reverb.Enabled || p.Reverb.Decay != 40 {
		t.Fatalf("reverb = %+v, want on, decay 40", p.Reverb)
	}
}

func TestGE200ReadsRealExportEQ(t *testing.T) {
	p := mustReadGE200Clean(t)
	if !p.EQ.Enabled || p.EQ.Bands[4] != ge200EQBandInverse(15) {
		t.Fatalf("eq = %+v, want band 5 = %d", p.EQ, ge200EQBandInverse(15))
	}
}

func TestGE200ReadsFreeLeadExport(t *testing.T) {
	m, _ := ModelByName("ge200")
	p, err := UnmarshalMOFor(m, readFixture(t, "ge200-lead.mo"))
	if err != nil {
		t.Fatalf("UnmarshalMOFor: %v", err)
	}
	if p.Name != "LEAD LIVEPLAYRO" {
		t.Fatalf("name = %q", p.Name)
	}
	if !p.Amp.Enabled || p.Amp.Gain != 88 || p.Amp.Master != 92 {
		t.Fatalf("amp = %+v, want gain 88, master 92", p.Amp)
	}
	if p.Delay.TimeMS != 408 {
		t.Fatalf("delay time = %d ms, want 408", p.Delay.TimeMS)
	}
}

func TestGE200RoundTripSemantic(t *testing.T) {
	m, _ := ModelByName("ge200")
	raw := readFixture(t, "ge200-clean.mo")

	first, err := UnmarshalMOFor(m, raw)
	if err != nil {
		t.Fatalf("first unmarshal: %v", err)
	}
	again, err := UnmarshalMOFor(m, MarshalMOFor(m, first))
	if err != nil {
		t.Fatalf("second unmarshal: %v", err)
	}
	if again != first {
		t.Fatalf("GE200 round trip mismatch:\n got %+v\nwant %+v", again, first)
	}
}

// The GE200's chain is reorderable, so a read→write round trip must keep the
// preset's own order instead of rewriting the device default.
func TestGE200RoundTripPreservesChainOrder(t *testing.T) {
	m, _ := ModelByName("ge200")

	p, err := UnmarshalMOFor(m, readFixture(t, "ge200-lead.mo"))
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	// ge200-lead.mo swaps CAB and NS: 1,2,3,5,4,6,7,8,9.
	want := [ge200OrderSize]uint8{1, 2, 3, 5, 4, 6, 7, 8, 9, 0}
	if p.ChainOrder != want {
		t.Fatalf("ChainOrder = %v, want %v", p.ChainOrder, want)
	}

	again, err := UnmarshalMOFor(m, MarshalMOFor(m, p))
	if err != nil {
		t.Fatalf("re-unmarshal: %v", err)
	}
	if again.ChainOrder != want {
		t.Fatalf("round-trip ChainOrder = %v, want %v", again.ChainOrder, want)
	}
}

func TestGE200WriteLayout(t *testing.T) {
	m, _ := ModelByName("ge200")
	p := New()
	p.Name = "Tone"
	p.Amp = Amp{Enabled: true, Type: 21, Gain: 80, Bass: 60, Mid: 45, Treble: 70, Presence: 55, Master: 65}
	p.Cab = Cab{Enabled: true, Type: 7, Mic: 0, Center: 50, Distance: 50, Tube: 50}
	p.Delay = Delay{Enabled: true, Type: 0, Level: 50, Feedback: 40, TimeMS: 450, Subdivision: 1}

	raw := MarshalMOFor(m, p)

	// Name at 524, 16 bytes.
	if got := trimName(raw[ge200NameOff : ge200NameOff+ge200NameSize]); got != "Tone" {
		t.Fatalf("name bytes = %q", got)
	}
	// Type is stored as type+1; switch is 1 when enabled.
	if raw[ge200ModulesOff+0] != p.FX.Type+1 {
		t.Fatalf("fx type = %d, want %d", raw[ge200ModulesOff+0], p.FX.Type+1)
	}
	if raw[ge200ModulesOff+2*ge200ModuleSize] != p.Amp.Type+1 || raw[ge200ModulesOff+2*ge200ModuleSize+1] != 1 {
		t.Fatalf("amp module = % x", raw[ge200ModulesOff+2*ge200ModuleSize:ge200ModulesOff+3*ge200ModuleSize])
	}
	if got := binary.LittleEndian.Uint16(raw[ge200DelayOff:]); got != 450 {
		t.Fatalf("delay time = %d, want 450", got)
	}
	// Chain order is the GE200's default: the noise gate first, then FX, DS,
	// AMP, CAB, EQ, MOD, DELAY, REVERB, and a trailing 0 in the rhythm slot.
	wantOrder := [ge200OrderSize]uint8{5, 1, 2, 3, 4, 6, 7, 8, 9, 0}
	for i := range wantOrder {
		if raw[ge200OrderOff+i] != wantOrder[i] {
			t.Fatalf("chain order[%d] = %d, want %d", i, raw[ge200OrderOff+i], wantOrder[i])
		}
	}
	// Checksum = sum of bytes 512..2047.
	var sum uint32
	for _, b := range raw[ge200OrderOff:] {
		sum += uint32(b)
	}
	if got := binary.LittleEndian.Uint16(raw[ge200ChecksumOff:]); got != uint16(sum&0xFFFF) {
		t.Fatalf("checksum = %#x, want %#x", got, uint16(sum&0xFFFF))
	}
}

// The flag after the checksum: every device-accepted export carries 0x01 here,
// and the device refuses a preset that carries 0x00 ("File error!").
func TestGE200WritesHeaderFlag(t *testing.T) {
	m, _ := ModelByName("ge200")
	raw := MarshalMOFor(m, New())
	if raw[ge200HeaderOff] != 0x01 {
		t.Fatalf("header flag @0x1FE = %#x, want 0x01", raw[ge200HeaderOff])
	}
}

func TestGE200UnmarshalRejectsShortFile(t *testing.T) {
	m, _ := ModelByName("ge200")
	if _, err := UnmarshalMOFor(m, make([]byte, ge200FileSize-1)); err == nil {
		t.Fatal("expected an error for a short GE200 .mo file")
	}
}

// The device's own export must satisfy the checksum rule we write, byte for
// byte: this is what turns the checksum from a guess into a fact.
func TestGE200RealExportsCarryOurChecksum(t *testing.T) {
	for _, name := range []string{"ge200-clean.mo", "ge200-lead.mo"} {
		raw := readFixture(t, name)

		var sum uint32
		for _, b := range raw[ge200OrderOff:] {
			sum += uint32(b)
		}
		stored := binary.LittleEndian.Uint16(raw[ge200ChecksumOff:])
		if stored != uint16(sum&0xFFFF) {
			t.Fatalf("%s checksum = %#x, want %#x", name, stored, uint16(sum&0xFFFF))
		}
	}
}

// A preset stores the delay model's index, so reading REVERSE as DYNAMIC would
// silently change a tone. The family's manual prints nine delay models and the
// firmware numbers them to nine - DYNAMIC eighth, TWO-HEAD ninth - so a list of
// eight would put DYNAMIC at the plain model before it.
func TestGE200DelayOrderMatchesTheDevice(t *testing.T) {
	m, _ := ModelByName("ge200")

	for index, want := range map[uint8]string{
		0: "DIGITAL", 1: "ANALOG", 2: "REAL", 3: "TAPE", 4: "MOD",
		5: "REVERSE", 6: "PINGPONG", 7: "DYNAMIC", 8: "DUAL DELAY",
	} {
		if got := m.EffectName("delay", index); got != want {
			t.Fatalf("delay model %d = %q, want %q", index, got, want)
		}
	}
	if got := len(m.Effects["delay"]); got != 9 {
		t.Fatalf("delay has %d models, want the device's 9", got)
	}
	if index, ok := m.EffectIndex("delay", "DUAL DELAY"); !ok || index != delayTwoHead {
		t.Fatalf("the two-head delay sits at %d, but the record writes its second time at %d",
			index, delayTwoHead)
	}
	if index, ok := m.EffectIndex("delay", "DYNAMIC"); !ok || index != delayDynamic {
		t.Fatalf("the dynamic delay sits at %d, but its threshold byte is written for %d",
			index, delayDynamic)
	}
}

// A real export uses a user IR slot, so the slots after the factory cabinets
// have to resolve to something.
func TestGE200CabIRSlotsAreNamed(t *testing.T) {
	m, _ := ModelByName("ge200")

	if got := m.CabName(25); got != "Accoustic 112" {
		t.Fatalf("cab 25 = %q, want the last factory cabinet", got)
	}
	if got := m.CabName(26); got != "IR-1" {
		t.Fatalf("cab 26 = %q, want the first user IR slot", got)
	}
	if p := mustReadGE200Clean(t); p.Cab.Type >= 26 {
		t.Logf("clean fixture uses IR slot %d", p.Cab.Type)
	}
	lead, err := ReadMOFileAny("testdata/ge200-lead.mo")
	if err != nil {
		t.Fatalf("reading the lead fixture failed: %v", err)
	}
	if lead.Cab.Type < 26 {
		t.Fatalf("lead fixture cab = %d, want a user IR slot (it is the fixture that showed the gap)", lead.Cab.Type)
	}
	if got := m.CabName(lead.Cab.Type); got == "" {
		t.Fatalf("lead fixture cab %d has no name", lead.Cab.Type)
	}
}

// MIC and TUBE select entries in the device's own lists (ten microphones, four
// tube types); a preset that carries noon there must not write a selector the
// device has no entry for.
func TestGE200CabSelectorsStayInRange(t *testing.T) {
	m, _ := ModelByName("ge200")
	// BuildPreset leaves unset selectors at their first entry; a hand-made preset
	// can still hold anything, so the writer has to cope.
	p := New()
	p.Name = "Selectors"
	p.Cab = Cab{Enabled: true, Type: 5, Mic: 50, Center: 50, Distance: 50, Tube: 50}

	raw := MarshalMOFor(m, p)
	cab := raw[ge200ModulesOff+3*ge200ModuleSize:][2:]
	if cab[0] >= ge200MicCount {
		t.Fatalf("mic selector = %d, want one of %d", cab[0], ge200MicCount)
	}
	if cab[3] >= ge200TubeCount {
		t.Fatalf("tube selector = %d, want one of %d", cab[3], ge200TubeCount)
	}
}
