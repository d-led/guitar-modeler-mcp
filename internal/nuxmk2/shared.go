package nuxmk2

import "github.com/d-led/guitar-modeler-mcp/internal/nux"

// sharedOnlyHeads are the head bytes the shared Mighty layout has and a MKII
// unit does not: the wah, the compressor and the equaliser. A MKII payload
// carries nothing there.
var sharedOnlyHeads = []int{0, 1, 4}

// Shared returns the MKII payload in the shared Mighty layout the neutral
// conversion reads. The unit's seven head bytes and the parameter slots are
// the same bytes; what the MKII payload does not carry — the chain order, the
// preset name and the tempo — reads as zero, so a reader sees the unit's fixed
// chain and no name.
func Shared(p Preset) (nux.Preset, error) {
	payload := make([]byte, nux.NumBytes)
	copy(payload, p.Marshal())
	sharedOnly(payload)
	return nux.Unmarshal(payload)
}

// FromShared is the other way: the shared Mighty payload a writer built, read
// as the MKII preset the unit takes. What the unit's payload does not carry is
// dropped, so the payload holds only the blocks the unit plays and its level.
func FromShared(p nux.Preset) (Preset, error) {
	payload := p.Marshal()[:NumBytes]
	sharedOnly(payload)
	return Unmarshal(payload)
}

// sharedOnly clears the bytes the two layouts do not share: the blocks a MKII
// unit has no head for, and everything the unit's payload stops before — the
// Plug Pro keeps its tempo, chain and name there.
func sharedOnly(payload []byte) {
	for _, head := range sharedOnlyHeads {
		payload[head] = 0
	}
	for slot := masterSlot + 1; slot < len(payload); slot++ {
		payload[slot] = 0
	}
}
