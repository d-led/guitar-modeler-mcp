package nux

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
)

// The MightyAmp patch container: a fixed 8404-byte file with a four-byte zero
// header, the preset payload's first 113 bytes (the same bytes a
// nux://MightyAmp: QR code carries) and zero padding. The app imports it as
// .mppropatch on the Plug Pro and .mspatch on the Space.
const (
	// PatchSize is the length of a patch container file.
	PatchSize = 8404
	// patchOffset is where the payload's first slice sits in the container.
	patchOffset = 4
	// patchSlice is how much of the payload the container holds (and what the
	// app's QR code encodes).
	patchSlice = 113
)

// sysExHeader is the first five bytes of every preset SysEx frame the device
// speaks: F0 43 58 70 0B (Cherub/NUX manufacturer id, private, preset
// message).
var sysExHeader = []byte{0xF0, 0x43, 0x58, 0x70, 0x0B}

// UnmarshalPatch parses a MightyAmp patch container.
func UnmarshalPatch(data []byte) (Preset, error) {
	if len(data) != PatchSize {
		return Preset{}, fmt.Errorf("NUX patch file is %d bytes, want %d", len(data), PatchSize)
	}
	payload := make([]byte, NumBytes)
	copy(payload, data[patchOffset:patchOffset+patchSlice])
	return Unmarshal(payload)
}

// MarshalPatch builds the MightyAmp patch container for a preset.
func MarshalPatch(p Preset) []byte {
	payload := p.Marshal()
	buf := make([]byte, PatchSize)
	copy(buf[patchOffset:], payload[:patchSlice])
	return buf
}

// UnmarshalSysex parses a preset out of a preset SysEx frame — the 136-byte
// reply or write frame F0 43 58 70 0B <dir> <slot> <128-byte payload> F7 —
// or out of a bare 128-byte payload.
func UnmarshalSysex(data []byte) (Preset, error) {
	if len(data) == NumBytes {
		return Unmarshal(data)
	}
	if len(data) < len(sysExHeader)+3 || data[len(data)-1] != 0xF7 {
		return Preset{}, fmt.Errorf("not a NUX preset SysEx frame (want F0 43 58 70 0B … F7)")
	}
	if string(data[:len(sysExHeader)]) != string(sysExHeader) {
		return Preset{}, fmt.Errorf("not a NUX preset SysEx frame: header % X", data[:len(sysExHeader)])
	}
	// header (5) + direction (1) + slot (1) + payload (128) + F7 (1)
	if len(data) != len(sysExHeader)+2+NumBytes+1 {
		return Preset{}, fmt.Errorf("NUX preset SysEx frame is %d bytes, want %d",
			len(data), len(sysExHeader)+2+NumBytes+1)
	}
	return Unmarshal(data[len(sysExHeader)+2 : len(sysExHeader)+2+NumBytes])
}

// WritePatchFile writes the preset as a MightyAmp patch container.
func WritePatchFile(path string, p Preset) error {
	return fileutil.WriteFile(path, MarshalPatch(p))
}

// ReadPatchFile reads a MightyAmp patch container.
func ReadPatchFile(path string) (Preset, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- the caller names the preset to read
	if err != nil {
		return Preset{}, err
	}
	return UnmarshalPatch(data)
}

// WriteFile writes a patch container chosen by the path's extension: a presets
// folder of .mppropatch files for the Plug Pro, .mspatch for the Space.
func WriteFile(path string, p Preset) error {
	return WritePatchFile(path, p)
}

// ReadFile reads a preset from a file: the MightyAmp patch container for the
// patch extensions, otherwise a SysEx preset frame (as captured over USB).
func ReadFile(path string) (Preset, error) {
	if isPatchExt(path) {
		return ReadPatchFile(path)
	}
	data, err := os.ReadFile(path) // #nosec G304 -- the caller names the preset to read
	if err != nil {
		return Preset{}, err
	}
	return UnmarshalSysex(data)
}

func isPatchExt(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mppropatch", ".mspatch":
		return true
	}
	return false
}
