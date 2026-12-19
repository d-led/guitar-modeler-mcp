package usb

import (
	"bytes"
	"testing"
)

func TestActivationFramesMatchTheTHR30IIProtocolDocument(t *testing.T) {
	header := encodeFrame(0x02, familyCommand, 0, 1, 0, headPayload(0x04, 4))
	wantHeader := []byte{
		0xf0, 0x00, 0x01, 0x0c, 0x24, 0x02, 0x4d, 0x00, 0x01, 0x00, 0x00, 0x07,
		0x00, 0x04, 0x00, 0x00, 0x00, 0x04, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0xf7,
	}
	if !bytes.Equal(header, wantHeader) {
		t.Fatalf("activation header = %x, want %x", header, wantHeader)
	}

	body := encodeFrame(0x02, familyCommand, 0, 2, 0, rawWord(0xdd54cd72))
	wantBody := []byte{
		0xf0, 0x00, 0x01, 0x0c, 0x24, 0x02, 0x4d, 0x00, 0x02, 0x00, 0x00, 0x03,
		0x28, 0x72, 0x4d, 0x54, 0x5d, 0x00, 0x00, 0x00, 0xf7,
	}
	if !bytes.Equal(body, wantBody) {
		t.Fatalf("activation body = %x, want %x", body, wantBody)
	}
}

func TestTHR10IIFramesUseModelZero(t *testing.T) {
	frame := encodeFrame(0x00, familyQuery, 0, 0, 0, headPayload(0x01, 0))
	want := []byte{
		0xf0, 0x00, 0x01, 0x0c, 0x22, 0x00, 0x4d, 0x00, 0x00, 0x00, 0x00, 0x07,
		0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0xf7,
	}
	if !bytes.Equal(frame, want) {
		t.Fatalf("THR10II frame = %x, want %x", frame, want)
	}
}

func TestFirmwareAnswerDecodesFromAnAnswerFrame(t *testing.T) {
	msg := encodeFrame(0x00, familyCommand, 0, 2, 0, wordPayload(0x01, 4, 0x01420067))
	f, ok := parseFrame(msg)
	if !ok {
		t.Fatal("parseFrame rejected a valid answer frame")
	}
	v, ok := firmwareCode(f.payload)
	if !ok || v != 0x01420067 {
		t.Fatalf("firmware code = 0x%08x (ok=%v), want 0x01420067", v, ok)
	}
}

func TestAckAndNackDecodeFromAnswerFrames(t *testing.T) {
	ack, ok := parseFrame(encodeFrame(0x00, familyCommand, 0, 0x57, 0, wordPayload(0x01, 4, 0)))
	if !ok {
		t.Fatal("parseFrame rejected the ack frame")
	}
	if v, ok := answerValue(ack.payload); !ok || v != 0 {
		t.Fatalf("ack value = 0x%08x (ok=%v), want 0", v, ok)
	}

	nack, ok := parseFrame(encodeFrame(0x00, familyCommand, 0, 0x57, 0, wordPayload(0x01, 4, notAck)))
	if !ok {
		t.Fatal("parseFrame rejected the nack frame")
	}
	if v, ok := answerValue(nack.payload); !ok || v != notAck {
		t.Fatalf("nack value = 0x%08x (ok=%v), want 0xffffffff", v, ok)
	}
}

func TestParseFrameRejectsIdentityReplies(t *testing.T) {
	identity := []byte{0xf0, 0x7e, 0x7f, 0x06, 0x02, 0x00, 0x01, 0x0c, 0x24, 0x00, 0x00, 0x00, 0x62, 0x00, 0x32, 0x01, 0xf7}
	if _, ok := parseFrame(identity); ok {
		t.Fatal("parseFrame accepted a universal identity reply")
	}
}
