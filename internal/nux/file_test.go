package nux_test

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/nux"
)

func TestPatchContainerCarriesThePayloadSliceTheAppImports(t *testing.T) {
	// given a preset
	p := nux.New()
	p.Name = "Patch Test"
	p.Heads[3] = nux.HeadState{Model: 12, On: true}

	// when it is written as the MightyAmp patch container
	data := nux.MarshalPatch(p)

	// then it is the 8404-byte container, zero-headed, with the payload's
	// first 113 bytes at offset 4 and zero padding after
	if len(data) != nux.PatchSize {
		t.Fatalf("patch = %d bytes, want %d", len(data), nux.PatchSize)
	}
	for i := 0; i < 4; i++ {
		if data[i] != 0 {
			t.Fatalf("header byte %d = %d, want 0", i, data[i])
		}
	}
	payload := p.Marshal()
	for i := 0; i < 113; i++ {
		if data[4+i] != payload[i] {
			t.Fatalf("byte %d = %d, want payload byte %d", 4+i, data[4+i], payload[i])
		}
	}
	for i := 4 + 113; i < len(data); i++ {
		if data[i] != 0 {
			t.Fatalf("padding byte %d = %d, want 0", i, data[i])
		}
	}
}

func TestPatchContainerRoundTrips(t *testing.T) {
	// given a preset with an amp and a name
	p := nux.New()
	p.Name = "Round Trip"
	p.Heads[3] = nux.HeadState{Model: 12, On: true}

	// when it goes through the container and back
	read, err := nux.UnmarshalPatch(nux.MarshalPatch(p))
	if err != nil {
		t.Fatalf("UnmarshalPatch: %v", err)
	}

	// then the modelled fields are the ones written
	if read.Name != "Round Trip" {
		t.Fatalf("name = %q", read.Name)
	}
	if read.Heads[3] != (nux.HeadState{Model: 12, On: true}) {
		t.Fatalf("amp head = %+v", read.Heads[3])
	}
}

func TestUnmarshalPatchRejectsAWrongSize(t *testing.T) {
	// given a file that is not the container's size (when it is read), then it
	// is refused rather than half parsed
	if _, err := nux.UnmarshalPatch(make([]byte, 100)); err == nil {
		t.Fatal("a 100-byte patch was accepted")
	}
}

func TestUnmarshalSysexReadsThePresetReplyFrame(t *testing.T) {
	// given a preset reply frame: F0 43 58 70 0B 02 <slot> <128 bytes> F7
	p := nux.New()
	p.Heads[3] = nux.HeadState{Model: 12, On: true}
	frame := append([]byte{0xF0, 0x43, 0x58, 0x70, 0x0B, 0x02, 0x00}, p.Marshal()...)
	frame = append(frame, 0xF7)

	// when it is parsed
	read, err := nux.UnmarshalSysex(frame)
	if err != nil {
		t.Fatalf("UnmarshalSysex: %v", err)
	}

	// then the payload inside the frame is the preset
	if read.Heads[3] != (nux.HeadState{Model: 12, On: true}) {
		t.Fatalf("amp head = %+v", read.Heads[3])
	}
}

func TestUnmarshalSysexRefusesAForeignFrame(t *testing.T) {
	// given a SysEx frame that is not a NUX preset message (when it is read),
	// then it is refused
	foreign := append([]byte{0xF0, 0x43, 0x29, 0x70, 0x0B, 0x02, 0x00}, make([]byte, nux.NumBytes)...)
	foreign = append(foreign, 0xF7)
	if _, err := nux.UnmarshalSysex(foreign); err == nil {
		t.Fatal("a foreign SysEx frame was accepted as a preset")
	}
}
