package nuxmk2

import (
	"testing"
)

// A payload written the way the MightyAmp app builds one reads back as the
// same preset: the head byte carries the model index with the bypass flag in
// bit 6, and every parameter sits in its own slot.
func TestAPayloadWrittenByTheAppReadsAsItsPreset(t *testing.T) {
	payload := appPayload(t)

	p, err := Unmarshal(payload)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !p.Heads[headIndex(t, HeadAmp)].On || p.Heads[headIndex(t, HeadAmp)].Model != 12 {
		t.Errorf("the amp head reads %+v, want model 12 playing", p.Heads[headIndex(t, HeadAmp)])
	}
	if p.Heads[headIndex(t, HeadReverb)].On {
		t.Error("the bypassed reverb head reads as playing")
	}
	tDel, _ := EffectOn(HeadDelay, 4)
	time := paramOf(t, tDel, "Time")
	if got := p.Byte(time.Slot); got != 61 {
		t.Errorf("the delay time sits at byte %d as %d, want 61", time.Slot, got)
	}
}

// Marshal is the app's rule the other way round: what the app wrote, the
// encoder writes back byte for byte.
func TestMarshalWritesThePayloadTheAppWould(t *testing.T) {
	payload := appPayload(t)
	p, err := Unmarshal(payload)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	got := p.Marshal()
	for i := range payload {
		if got[i] != payload[i] {
			t.Fatalf("byte %d is 0x%02X after a round trip, the app wrote 0x%02X", i, got[i], payload[i])
		}
	}
}

// A preset set through the API comes out of its payload the other side.
func TestAPresetSetByHandRoundTrips(t *testing.T) {
	p := New()
	p.Heads[headIndex(t, HeadAmp)] = HeadState{Model: 24, On: true}
	p.Heads[headIndex(t, HeadDelay)] = HeadState{Model: 4, On: true}
	amp, ok := EffectOn(HeadAmp, 24)
	if !ok {
		t.Fatal("the amp head has no model 24")
	}
	drive := paramOf(t, amp, "Gain")
	p.SetByte(drive.Slot, drive.Byte(73))
	p.Level = 100

	back, err := Unmarshal(p.Marshal())
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if back.Heads != p.Heads {
		t.Errorf("the heads came back as %+v, set %+v", back.Heads, p.Heads)
	}
	if got := back.Byte(drive.Slot); got != drive.Byte(73) {
		t.Errorf("the gain came back at byte position %d, set %d", got, drive.Byte(73))
	}
	if back.Level != 100 {
		t.Errorf("the patch level came back as %d, set 100", back.Level)
	}
}

// A blank preset starts on the first model of every head, with every block
// switched off, so nothing plays until a caller asks for it.
func TestABlankPresetPlaysNothing(t *testing.T) {
	p := New()
	for _, h := range Heads() {
		st := p.Heads[h.Index]
		if st.On {
			t.Errorf("the blank preset's %s block is switched on", h.Key)
		}
		if first := Effects(h.Key); len(first) > 0 && st.Model != first[0].Index {
			t.Errorf("the blank preset's %s block is model %d, want the first one (%d)",
				h.Key, st.Model, first[0].Index)
		}
	}
}

// A payload of the wrong length is refused rather than half read.
func TestAPayloadOfTheWrongLengthIsRefused(t *testing.T) {
	if _, err := Unmarshal(make([]byte, NumBytes-1)); err == nil {
		t.Fatal("a 112-byte payload was read as a MKII preset")
	}
}

// appPayload builds a payload the way the MightyAmp app does: per block, the
// model index into the head byte plus the bypass flag when the block is off,
// and each parameter's stored byte into its slot.
func appPayload(t *testing.T) []byte {
	t.Helper()
	payload := make([]byte, NumBytes)
	payload[masterSlot] = 80

	amp, ok := EffectOn(HeadAmp, 12)
	if !ok {
		t.Fatal("the amp head has no model 12")
	}
	writeBlock(t, payload, amp, true)

	delay, ok := EffectOn(HeadDelay, 4)
	if !ok {
		t.Fatal("the delay head has no model 4")
	}
	writeBlock(t, payload, delay, true)
	if p := paramOf(t, delay, "Time"); true {
		payload[p.Slot] = 61
	}

	reverb, ok := EffectOn(HeadReverb, 2)
	if !ok {
		t.Fatal("the reverb head has no model 2")
	}
	writeBlock(t, payload, reverb, false)
	return payload
}

// writeBlock is the app's getNuxPayload: the head byte and the model's stored
// defaults, with the bypass flag set when the block is off.
func writeBlock(t *testing.T, payload []byte, e Effect, on bool) {
	t.Helper()
	head, ok := HeadByKey(e.Head)
	if !ok {
		t.Fatalf("no %s head", e.Head)
	}
	b := byte(e.Index & 0x3f) // #nosec G115 -- the app masks the model index into the head byte
	if !on {
		b |= 0x40 // the app's bypass bit: set means off
	}
	payload[head.Index] = b
	for _, def := range e.Params {
		if def.Slot == NoSlot {
			continue
		}
		payload[def.Slot] = def.Byte(def.Default)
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

// paramOf is a model's knob by name.
func paramOf(t *testing.T, e Effect, name string) ParamDef {
	t.Helper()
	for _, def := range e.Params {
		if def.Name == name {
			return def
		}
	}
	t.Fatalf("%s has no %q knob", e.Name, name)
	return ParamDef{}
}
