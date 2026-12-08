package gp200

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// TestFactoryPresetCarriesTheDefaultWiring: a factory preset stores no
// footswitch or pedal wiring of its own, so it decodes to the device's default
// rather than to eight empty records. That is the state a new preset is in.
func TestFactoryPresetCarriesTheDefaultWiring(t *testing.T) {
	data := mustRead(t, "factory-50s-plexi.prst")

	exp, ctrl := decodeControls(data)
	if wantExp, wantCtrl := defaultExpAssignments(), defaultCtrlAssignments(); exp != wantExp || ctrl != wantCtrl {
		t.Fatalf("factory wiring = %+v / %+v, want the device defaults", exp, ctrl)
	}
}

// wiredPreset writes a preset with wiring that is deliberately not the device
// default, so a decoded default can only come from the fallback.
func wiredPreset(t *testing.T) []byte {
	t.Helper()
	p := New()
	p.PatchName = "Wired"
	p.Exp[2] = ExpAssignment{Page: 0, Item: 2, Block: 8, ParamIndex: 0, Max: 50}
	p.Ctrl[1] = CtrlAssignment{Index: 1, BlockMask: 1 << 3, State: 1}
	data, err := p.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	return data
}

// Where the CTRL records begin in the controls tail: 8 padding bytes, nine
// 16-byte EXP records and three 8-byte opaque records, as laid out in prst.go.
const ctrlRecordsStart = ctrlTailStart + 8 + 9*16 + 3*8

// A preset whose control records are absent or unreadable still decodes: the
// device's own default wiring comes back rather than a half-applied tail, so a
// damaged file cannot silently move some footswitches and not others.
func TestDecodeControlsFallsBackToTheDefaults(t *testing.T) {
	data := wiredPreset(t)
	wantExp, wantCtrl := defaultExpAssignments(), defaultCtrlAssignments()

	// the intact preset is not the default, or this test would prove nothing
	if exp, ctrl := decodeControls(data); exp == wantExp && ctrl == wantCtrl {
		t.Fatal("the wired preset decodes to the defaults")
	}

	for _, tc := range []struct {
		what   string
		damage func([]byte) []byte
	}{
		{"no controls tail at all", func(b []byte) []byte { return b[:ctrlTailStart] }},
		{"a record cut short", func(b []byte) []byte { return b[:ctrlRecordsStart+6] }},
		{"a record that overstates its size", func(b []byte) []byte {
			off := skipPadding(b, ctrlTailStart)
			binary.LittleEndian.PutUint16(b[off+2:], uint16(len(b)))
			return b
		}},
		{"a record type nobody writes", func(b []byte) []byte {
			off := skipPadding(b, ctrlTailStart)
			binary.LittleEndian.PutUint16(b[off:], 0xFFFF)
			return b
		}},
	} {
		t.Run(tc.what, func(t *testing.T) {
			damaged := tc.damage(bytes.Clone(data))

			exp, ctrl := decodeControls(damaged)

			if exp != wantExp || ctrl != wantCtrl {
				t.Fatalf("decodeControls with %s did not fall back to the defaults:\nexp  %+v\nctrl %+v", tc.what, exp, ctrl)
			}
		})
	}
}

// The records, not the byte after them, carry the wiring: a preset cut off
// after its last record keeps its own assignments.
func TestDecodeControlsKeepsACompleteTailWithoutItsFooter(t *testing.T) {
	data := wiredPreset(t)
	wantExp, wantCtrl := decodeControls(data)

	withoutFooter := bytes.Clone(data[:len(data)-6]) // the C0 04 00 00 00 00 terminator

	if exp, ctrl := decodeControls(withoutFooter); exp != wantExp || ctrl != wantCtrl {
		t.Fatalf("dropping the footer lost the wiring:\ngot  %+v\nwant %+v", ctrl, wantCtrl)
	}
}

// TestRoutingRoundTrip pins the signal-chain reorder bytes.
func TestRoutingRoundTrip(t *testing.T) {
	p := New()
	// Swap DLY (8) before RVB (9): a plausible reorder.
	p.Routing[8], p.Routing[9] = p.Routing[9], p.Routing[8]
	data, err := p.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	back, err := Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if back.Routing[8] != 9 || back.Routing[9] != 8 {
		t.Fatalf("routing not preserved: %v", back.Routing)
	}
}
