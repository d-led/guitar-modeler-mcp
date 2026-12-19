package usb

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"testing"
	"time"
)

type fakeTransport struct {
	in     chan []byte
	sent   [][]byte
	closed bool
}

func newFakeTransport() *fakeTransport {
	return &fakeTransport{in: make(chan []byte, 32)}
}

func (f *fakeTransport) Send(msg []byte) error {
	f.sent = append(f.sent, append([]byte(nil), msg...))
	return nil
}

func (f *fakeTransport) Receive(ctx context.Context) ([]byte, error) {
	select {
	case msg := <-f.in:
		return msg, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (f *fakeTransport) Close() error {
	f.closed = true
	return nil
}

const imageVersionReply = "\xf0\x00\x01\x0c\x24\x00\x7e\x7f\x06\x02L6ImageType:main\x00L6ImageVersion:1.5.0.0.b\x00\xf7"

func queueActivation(f *fakeTransport, symRaw []byte, ack uint32) {
	f.in <- []byte(imageVersionReply)
	f.in <- encodeFrame(familyCommand, 0, 2, 0, wordPayload(0x01, 4, 0x01320062))
	tablePayload := append(append(rawWord(0x01), rawWord(uint32(len(symRaw)))...), symRaw...)
	f.in <- encodeFrame(familyCommand, 0, 1, 0, tablePayload)
	f.in <- encodeFrame(familyCommand, 0, 3, 0, wordPayload(0x01, 4, ack))
}

func TestActivateRunsTheInquirySymbolTableAndKeySequence(t *testing.T) {
	f := newFakeTransport()
	symRaw := syntheticSymbolTable(patchSymbolNames...)
	queueActivation(f, symRaw, 0)

	c := NewClient(f)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := c.Activate(ctx); err != nil {
		t.Fatalf("Activate: %v", err)
	}

	key := MagicKey(symRaw)
	assertFrames(t, f.sent, [][]byte{
		identityRequest,
		encodeFrame(familyQuery, 0, 0, 0, headPayload(0x01, 0)),
		encodeFrame(familyCommand, 0, 1, 0, headPayload(0x03, 0)),
		encodeFrame(familyCommand, 0, 2, 0, headPayload(0x04, 4)),
		encodeFrame(familyCommand, 0, 3, 0, rawWord(key)),
	})
	assertStatus(t, c.Status(), key)
	if !c.activated {
		t.Error("client not marked activated")
	}
}

func assertFrames(t *testing.T, got, want [][]byte) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("sent %d frames, want %d", len(got), len(want))
	}
	for i := range want {
		if !bytes.Equal(got[i], want[i]) {
			t.Errorf("frame %d = %x, want %x", i, got[i], want[i])
		}
	}
}

func assertStatus(t *testing.T, st Status, key uint32) {
	t.Helper()
	if st.Firmware != "1.5.0.0.b" || st.FirmwareCode != "0x01320062" {
		t.Errorf("status firmware = %q (%s)", st.Firmware, st.FirmwareCode)
	}
	if st.Symbols != len(patchSymbolNames) || !st.Activated {
		t.Errorf("status = %+v", st)
	}
	if want := fmt.Sprintf("0x%08X", key); st.MagicKey != want {
		t.Errorf("status magic key = %q, want %q", st.MagicKey, want)
	}
}

func TestActivateReportsNackAndWrongKey(t *testing.T) {
	for _, tc := range []struct {
		name string
		ack  uint32
		want error
	}{
		{"not ack", notAck, ErrNotAck},
		{"wrong key", wrongKeyNack, ErrWrongKey},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFakeTransport()
			queueActivation(f, syntheticSymbolTable(patchSymbolNames...), tc.ack)
			c := NewClient(f)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if err := c.Activate(ctx); !errors.Is(err, tc.want) {
				t.Fatalf("Activate error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestSelectUserSettingSendsTheBCommandAndWaitsForAck(t *testing.T) {
	f := newFakeTransport()
	symRaw := syntheticSymbolTable(patchSymbolNames...)
	queueActivation(f, symRaw, 0)
	f.in <- encodeFrame(familyCommand, 0, 9, 0, wordPayload(0x01, 4, 0))

	c := NewClient(f)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := c.SelectUserSetting(ctx, 3); err != nil {
		t.Fatalf("SelectUserSetting: %v", err)
	}

	last := f.sent[len(f.sent)-1]
	frame, ok := parseFrame(last)
	if !ok {
		t.Fatal("select frame did not decode")
	}
	if frame.ab != 1 {
		t.Fatalf("select frame ab = %d, want B-command (1)", frame.ab)
	}
	wantPayload := wordPayload(0x0e, 4, 2) // setting 3 is zero-based 2
	if !bytes.Equal(frame.payload, wantPayload) {
		t.Fatalf("select payload = %x, want %x", frame.payload, wantPayload)
	}
}

func TestSelectUserSettingRefusesAnOutOfRangeSetting(t *testing.T) {
	c := NewClient(newFakeTransport())
	if err := c.SelectUserSetting(context.Background(), 0); err == nil {
		t.Fatal("accepted user setting 0")
	}
	if err := c.SelectUserSetting(context.Background(), 6); err == nil {
		t.Fatal("accepted user setting 6")
	}
}

func TestUploadPatchTargetsTheRequestedSlot(t *testing.T) {
	f := newFakeTransport()
	symRaw := syntheticSymbolTable(patchSymbolNames...)
	queueActivation(f, symRaw, 0)
	f.in <- encodeFrame(familyCommand, 0, 4, 0, wordPayload(0x01, 4, 0))

	c := NewClient(f)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := c.UploadPatch(ctx, sampleEnginePreset(), 2); err != nil {
		t.Fatalf("UploadPatch: %v", err)
	}

	headerStart := 5 // after the five activation frames
	if len(f.sent) <= headerStart {
		t.Fatalf("upload sent no frames")
	}
	header, ok := parseFrame(f.sent[headerStart])
	if !ok {
		t.Fatal("upload header did not decode")
	}
	if got := binary.LittleEndian.Uint32(header.payload[8:12]); got != 1 {
		t.Fatalf("upload header slot = %d, want 1 (user setting 2 is zero-based 1)", got)
	}
}

func TestPatchSlotMapsActiveAndUserMemories(t *testing.T) {
	for _, tc := range []struct {
		slot int
		want uint32
		err  bool
	}{
		{0, 0xffffffff, false},
		{1, 0, false},
		{5, 4, false},
		{-1, 0, true},
		{6, 0, true},
	} {
		got, err := patchSlot(tc.slot)
		if (err != nil) != tc.err {
			t.Errorf("patchSlot(%d) error = %v, want err=%v", tc.slot, err, tc.err)
			continue
		}
		if !tc.err && got != tc.want {
			t.Errorf("patchSlot(%d) = 0x%08x, want 0x%08x", tc.slot, got, tc.want)
		}
	}
}
