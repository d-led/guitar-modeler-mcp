package nuxmk2

import (
	"fmt"

	"github.com/d-led/guitar-modeler-mcp/internal/nux"
)

// The MKII preset payload's layout: the first 113 bytes of the shared Mighty
// payload (PresetDataIndexPlugPro), which is what a nux://MightyAmp: QR link
// carries. Seven head bytes hold a block each, the parameter slots follow, and
// the patch level sits at byte 84. The unit's chain is fixed, so the payload
// carries no chain order, no preset name and no tempo.
const (
	// NumBytes is the length of the preset payload a MKII unit exchanges.
	NumBytes = 113

	numHeads   = 10 // head bytes 0..9; a MKII unit uses seven of them
	masterSlot = 84
)

// Preset is one Mighty Lite MKII / Mighty 8BT MKII preset: the payload the
// unit's app exchanges as a QR link.
type Preset struct {
	// Level is the patch level at byte 84, the stored decibel position.
	Level byte
	// Heads is the state of every head, indexed by head byte offset.
	Heads [numHeads]HeadState
	// raw is the payload the preset was read from; Marshal patches the bytes
	// the struct models into it, so every other byte round-trips untouched.
	raw []byte
}

// Chain returns the unit's block order: a MKII chain is not reorderable, so
// the factory order is the only one there is.
func (p Preset) Chain() []int {
	return append([]int(nil), defaultChain...)
}

// Unmarshal parses a 113-byte MKII preset payload.
func Unmarshal(data []byte) (Preset, error) {
	if len(data) != NumBytes {
		return Preset{}, fmt.Errorf("NUX MKII preset payload is %d bytes, want %d", len(data), NumBytes)
	}
	p := Preset{raw: append([]byte(nil), data...), Level: data[masterSlot]}
	nux.ReadHeads(p.raw, heads, p.Heads[:])
	return p, nil
}

// Marshal encodes the preset back into its 113-byte payload.
func (p Preset) Marshal() []byte {
	out := append([]byte(nil), p.raw...)
	if len(out) != NumBytes {
		out = append(out, make([]byte, NumBytes-len(out))...)
	}
	out[masterSlot] = p.Level
	nux.WriteHeads(out, heads, p.Heads[:])
	return out
}

// Byte returns the stored payload byte at a slot.
func (p Preset) Byte(slot int) byte {
	return nux.SlotByte(p.raw, slot)
}

// SetByte writes a stored payload byte at a slot.
func (p *Preset) SetByte(slot int, b byte) {
	nux.SetSlotByte(p.raw, slot, b)
}

// New returns a blank preset: every head at the first model of its head,
// switched off, with the payload's untouched level.
func New() Preset {
	p := Preset{raw: make([]byte, NumBytes)}
	for _, h := range heads {
		p.Heads[h.Index] = HeadState{Model: firstIndexOn(h.Key)}
	}
	return p
}

// firstIndexOn is the wire index of the first model listed on a head — the
// model a fresh preset selects.
func firstIndexOn(head string) int {
	first := 0
	for _, e := range Effects(head) {
		if first == 0 || e.Index < first {
			first = e.Index
		}
	}
	return first
}
