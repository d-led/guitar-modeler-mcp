package nux

import (
	"fmt"
	"strings"
)

// The 128-byte preset payload's fixed layout (PresetDataIndexPlugPro): head
// bytes 0..9, parameter slot groups 11..83, patch level at byte 84, tap-tempo
// bytes 85..87, the reorderable chain at 89..99, the preset name at 100..115
// and the app's own bookkeeping from 116.
const (
	// NumBytes is the length of the preset payload the device keeps per slot.
	NumBytes = 128

	numHeads    = 10 // modeled heads: bytes 0..9 (the send/return head 10 is unmodelled)
	chainLength = 9  // heads in the reorderable chain (every modeled head but the wah)
	linkOffset  = 89 // LINK1..LINK11
	linkStride  = 11
	bpmHigh     = 86
	bpmLow      = 87
	nameOffset  = 100 // UserName1..16
	// NameLimit is the length of the preset's name field in the payload.
	NameLimit = 16
	// MasterSlot is the patch level byte, and LevelUnity the position that
	// level is 0 dB at — a written preset carries it when nothing set a level.
	MasterSlot = 84
	LevelUnity = 50

	bypassMask = 0x40 // set when the head is bypassed
	modelMask  = 0x3f // the head's model wire index
)

// Preset is one Mighty Plug Pro / Mighty Space preset: the 128-byte payload
// the device keeps in each of its seven slots.
type Preset struct {
	// Name is the preset name, stored in the 16-byte name field.
	Name string
	// Tempo is the preset tempo in BPM; 0 means the payload carried none.
	Tempo uint16
	// Chain is the block heads in play order, as head byte offsets (see Heads).
	Chain []int
	// Heads is the state of every modeled head, indexed by head byte offset.
	Heads [numHeads]HeadState
	// raw is the payload the preset was read from; Marshal patches the bytes
	// the struct models into it, so every other byte round-trips untouched.
	raw [NumBytes]byte
}

// HeadState is one head's model choice and bypass state.
type HeadState struct {
	// Model is the wire index of the model on this head.
	Model int
	// On reports whether the head's block plays (the payload stores bypass).
	On bool
}

// StoredName returns the name exactly as the payload stores it — the first
// NameLimit printable characters. The second result reports whether the input
// had to be shortened.
func StoredName(name string) (string, bool) {
	field := []byte(name)
	if len(field) > NameLimit {
		return string(field[:NameLimit]), true
	}
	return name, false
}

// Unmarshal parses a 128-byte preset payload.
func Unmarshal(data []byte) (Preset, error) {
	if len(data) != NumBytes {
		return Preset{}, fmt.Errorf("NUX preset payload is %d bytes, want %d", len(data), NumBytes)
	}
	var p Preset
	copy(p.raw[:], data)
	p.Name = readASCII(data[nameOffset : nameOffset+NameLimit])
	p.Tempo = uint16(data[bpmHigh]&0x7f)<<7 | uint16(data[bpmLow]&0x7f)
	ReadHeads(data, heads, p.Heads[:])
	p.Chain = readChain(data)
	return p, nil
}

// Marshal encodes the preset back into its 128-byte payload.
func (p Preset) Marshal() []byte {
	buf := p.raw
	WriteHeads(buf[:], heads, p.Heads[:])
	writeChain(buf[:], p.Chain)
	writeASCII(buf[nameOffset:nameOffset+NameLimit], p.Name)
	buf[bpmHigh] = byte((p.Tempo >> 7) & 0x7f) // #nosec G115 -- masked to the 7-bit tempo pair
	buf[bpmLow] = byte(p.Tempo & 0x7f)         // #nosec G115 -- masked to the 7-bit tempo pair
	out := make([]byte, NumBytes)
	copy(out, buf[:])
	return out
}

// Byte returns the stored payload byte at a slot, so a decoder reads a knob
// where the device keeps it.
func (p Preset) Byte(slot int) byte {
	return SlotByte(p.raw[:], slot)
}

// SetByte writes a stored payload byte at a slot.
func (p *Preset) SetByte(slot int, b byte) {
	SetSlotByte(p.raw[:], slot, b)
}

// SlotByte reads the byte a slot names, and answers 0 for a slot the payload
// does not have. Every Mighty payload is addressed this way.
func SlotByte(payload []byte, slot int) byte {
	if slot < 0 || slot >= len(payload) {
		return 0
	}
	return payload[slot]
}

// SetSlotByte writes a byte at a slot the payload has.
func SetSlotByte(payload []byte, slot int, b byte) {
	if slot < 0 || slot >= len(payload) {
		return
	}
	payload[slot] = b
}

// New returns a blank preset: every modeled head at the first model of its
// head, switched off, in the factory chain order, with no name and no tempo.
func New() Preset {
	var p Preset
	for _, h := range heads {
		p.Heads[h.Index] = HeadState{Model: firstModelOn(h.Key)}
	}
	p.Chain = append([]int(nil), defaultChain...)
	return p
}

// firstModelOn is the wire index of the first model listed on a head — the
// model a fresh preset selects.
func firstModelOn(head string) int {
	first := 0
	for _, e := range effects {
		if strings.EqualFold(e.Head, head) && (first == 0 || e.Index < first) {
			first = e.Index
		}
	}
	return first
}

// ReadHeads sets every head's model choice and bypass state from a payload.
// Every Mighty unit stores a head byte this way, so a payload reader of any
// of them reads its heads through here.
func ReadHeads(data []byte, heads []Head, states []HeadState) {
	for _, h := range heads {
		states[h.Index] = DecodeHead(data[h.Index])
	}
}

// WriteHeads is the inverse of ReadHeads: it puts the head states back into
// the payload's head bytes.
func WriteHeads(buf []byte, heads []Head, states []HeadState) {
	for _, h := range heads {
		buf[h.Index] = EncodeHead(states[h.Index])
	}
}

// DecodeHead splits a head byte into its model index and bypass state. The
// device stores bypass in bit 6 — set means off — the opposite of what a
// reader expects, so the bit is read back inverted here. Every Mighty unit
// stores a head byte this way, the MKII pair included.
func DecodeHead(b byte) HeadState {
	return HeadState{Model: int(b & modelMask), On: b&bypassMask == 0}
}

// EncodeHead is the inverse of DecodeHead.
func EncodeHead(st HeadState) byte {
	b := byte(st.Model & modelMask) // #nosec G115 -- masked to the head byte's index field
	if !st.On {
		b |= bypassMask
	}
	return b
}

// modeled reports whether a head byte offset carries a chain block: the nine
// modeled heads the payload reorders (everything but the wah and the loop).
func modeled(head int) bool {
	for _, h := range modeledOrder {
		if h == head {
			return true
		}
	}
	return false
}

// readChain returns the payload's chain as head byte offsets: every modeled
// head the LINK bytes name, once, in their order; a modeled head left out
// keeps its factory position at the end.
func readChain(data []byte) []int {
	seen := make(map[int]bool, chainLength)
	chain := make([]int, 0, chainLength)
	for i := 0; i < linkStride && len(chain) < chainLength; i++ {
		head := int(data[linkOffset+i])
		if !modeled(head) || seen[head] {
			continue
		}
		seen[head] = true
		chain = append(chain, head)
	}
	for _, head := range defaultChain {
		if len(chain) >= chainLength {
			break
		}
		if seen[head] {
			continue
		}
		seen[head] = true
		chain = append(chain, head)
	}
	return chain
}

// writeChain writes the chain into the LINK bytes, padding the rest with zero.
func writeChain(buf []byte, chain []int) {
	link := buf[linkOffset : linkOffset+linkStride]
	for i := range link {
		link[i] = 0
	}
	for i, head := range chain {
		if i >= len(link) {
			break
		}
		link[i] = byte(head) // #nosec G115 -- a head byte offset
	}
}

// readASCII reads a zero-terminated ASCII field.
func readASCII(field []byte) string {
	end := len(field)
	for i, b := range field {
		if b == 0 {
			end = i
			break
		}
	}
	return strings.TrimRight(string(field[:end]), " ")
}

// writeASCII writes an ASCII field, zero-padded and cut at the field's length.
func writeASCII(field []byte, s string) {
	for i := range field {
		field[i] = 0
	}
	for i := 0; i < len(s) && i < len(field); i++ {
		field[i] = s[i]
	}
}
