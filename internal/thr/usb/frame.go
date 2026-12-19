package usb

import (
	"bytes"
	"encoding/binary"
)

// THR-II SysEx framing. A frame starts with the Line 6/Yamaha manufacturer id
// and the THR-II family/device bytes, followed by the command grouping (A/B),
// a frame counter, a payload-series index, a two-digit length field and the
// bitbucketed payload:
//
//	F0 00 01 0C 24 02 4D <ab> <counter> <index> <l2> <l1> <bucketed...> F7
//
// The response header has the same shape with `24 02 4D`.
const (
	sysexStart    = 0xf0
	sysexEnd      = 0xf7
	familyQuery   = 0x22
	familyCommand = 0x24
	deviceByte    = 0x4d

	notAck       = 0xffffffff
	wrongKeyNack = 0xfffffff9
)

// identityRequest asks the THR for its universal MIDI identity. The amp
// answers every inquiry but only enables its SysEx control interface after the
// activation handshake in client.go.
var identityRequest = []byte{0xf0, 0x7e, 0x7f, 0x06, 0x01, 0xf7}

// encodeFrame builds one THR SysEx frame around a raw (unbucketed) payload.
// raw must be non-empty; its length determines the two-digit length field.
// model is the model byte from the amp's universal identity reply: 0x00 for a
// THR10II, 0x02 for a THR30II. The THR10II ignores frames addressed to the
// THR30II's model byte.
func encodeFrame(model, family, request, counter, index byte, raw []byte) []byte {
	if len(raw) == 0 {
		return nil
	}
	payloadLen := len(raw)
	l2 := byte((payloadLen - 1) / 16) // #nosec G115 -- the length field is two bounded nibbles
	l1 := byte((payloadLen - 1) % 16) // #nosec G115 -- the length field is two bounded nibbles
	encoded := Enbucket(raw)

	out := make([]byte, 0, 12+len(encoded)+1)
	out = append(out,
		sysexStart, 0x00, 0x01, 0x0c, family, model, deviceByte,
		request, counter, index, l2, l1,
	)
	out = append(out, encoded...)
	out = append(out, sysexEnd)
	return out
}

// inFrame is one decoded THR-to-PC frame.
type inFrame struct {
	request byte
	counter byte
	index   byte
	payload []byte
}

var framePrefix = []byte{sysexStart, 0x00, 0x01, 0x0c, familyCommand}

// parseFrame decodes a THR-to-PC frame. Identity replies and other non-THR
// SysEx are not frames, so false is returned for them.
func parseFrame(msg []byte) (inFrame, bool) {
	if len(msg) < 21 || !bytes.HasPrefix(msg, framePrefix) || msg[6] != deviceByte || msg[len(msg)-1] != sysexEnd {
		return inFrame{}, false
	}
	payloadLen := int(msg[10])*16 + int(msg[11]) + 1
	raw, ok := Debucket(msg[12:len(msg)-1], payloadLen)
	if !ok {
		return inFrame{}, false
	}
	return inFrame{
		request: msg[7],
		counter: msg[8],
		index:   msg[9],
		payload: raw,
	}, true
}

// answerValue reads the 12-byte answer payload (opcode 01, length 4, value).
// The length field is what distinguishes an answer from a dump.
func answerValue(payload []byte) (value uint32, ok bool) {
	if len(payload) < 12 {
		return 0, false
	}
	if binary.LittleEndian.Uint32(payload[0:4]) != 0x01 ||
		binary.LittleEndian.Uint32(payload[4:8]) != 4 {
		return 0, false
	}
	return binary.LittleEndian.Uint32(payload[8:12]), true
}

// firmwareCode is the 32-bit value the amp returns for its firmware version:
// the high byte is the major, the next the minor, then patch, then build
// letter ('b' = 0x62). For example 0x01320062 is 1.50.0b.
func firmwareCode(payload []byte) (uint32, bool) {
	return answerValue(payload)
}

// rawWord returns a 4-byte little-endian word.
func rawWord(v uint32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, v)
	return b
}

// headPayload builds the 8-byte "opcode + length" header frame payload used
// by parameter-style commands (#S2, activation, symbol-table request).
func headPayload(opcode byte, bodyLen uint32) []byte {
	b := make([]byte, 8)
	b[0] = opcode
	binary.LittleEndian.PutUint32(b[4:8], bodyLen)
	return b
}

// wordPayload joins 32-bit little-endian words, the shape of a body payload.
func wordPayload(words ...uint32) []byte {
	b := make([]byte, 0, 4*len(words))
	for _, w := range words {
		b = append(b, rawWord(w)...)
	}
	return b
}
