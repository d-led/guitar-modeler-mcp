package gp200

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// TestDecodeUserControls verifies the EXP/CTRL assignment records of a real
// user preset decode to the expected wiring.
func TestDecodeUserControls(t *testing.T) {
	p, err := Unmarshal(mustRead(t, "user-fender-twin.prst"))
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	// The device default wires EXP1 Mode A Para 1 to the VOL block (10).
	if p.Exp[0].Page != 0 || p.Exp[0].Item != 0 || p.Exp[0].Block != 10 {
		t.Fatalf("EXP1 Mode A Para 1 = %+v, want VOL block 10", p.Exp[0])
	}
	// All eight CTRL records must be present with their index.
	for i := range p.Ctrl {
		if p.Ctrl[i].Index != i {
			t.Fatalf("Ctrl[%d].Index = %d, want %d", i, p.Ctrl[i].Index, i)
		}
	}
}

// TestControlsRoundTrip builds a preset with custom footswitch and pedal
// assignments, re-decodes it, and checks the assignments and byte stability.
func TestControlsRoundTrip(t *testing.T) {
	p := New()
	p.PatchName = "Ctrl Test"
	// CTRL 1 toggles DST (block 2) and DLY (block 8); saved state on.
	p.Ctrl[0] = CtrlAssignment{Index: 0, BlockMask: 1<<2 | 1<<8, State: 1}
	// EXP1 Mode A Para 3 sweeps the DLY block's Mix (param 0), 0..50.
	p.Exp[2] = ExpAssignment{Page: 0, Item: 2, Block: 8, ParamIndex: 0, Min: 0, Max: 50}

	data, err := p.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	back, err := Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if back.Ctrl[0].BlockMask != 1<<2|1<<8 || back.Ctrl[0].State != 1 {
		t.Fatalf("Ctrl[0] = %+v", back.Ctrl[0])
	}
	if back.Exp[2].Block != 8 || back.Exp[2].ParamIndex != 0 || back.Exp[2].Max != 50 {
		t.Fatalf("Exp[2] = %+v", back.Exp[2])
	}
	// A second marshal must be byte-identical (synthetic round-trip stability).
	again, err := back.Marshal()
	if err != nil {
		t.Fatalf("second Marshal: %v", err)
	}
	if !bytes.Equal(again, data) {
		t.Fatal("second round-trip not byte-identical")
	}
}

// Where the CTRL records begin in the controls tail: 8 padding bytes, nine
// 16-byte EXP records and three 8-byte opaque records, as laid out in prst.go.
const ctrlRecordsStart = ctrlTailStart + 8 + 9*16 + 3*8

// A preset whose control records are absent or unreadable still decodes: the
// device's own default wiring comes back rather than a half-applied tail, so a
// damaged file cannot silently move some footswitches and not others.
func TestDecodeControlsFallsBackToTheDefaults(t *testing.T) {
	data := mustRead(t, "user-fender-twin.prst")
	wantExp, wantCtrl := defaultExpAssignments(), defaultCtrlAssignments()

	// the intact preset is not the default, or this test would prove nothing
	if exp, ctrl := decodeControls(data); exp == wantExp && ctrl == wantCtrl {
		t.Fatal("the user preset decodes to the defaults; pick another fixture")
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
	data := mustRead(t, "user-fender-twin.prst")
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
