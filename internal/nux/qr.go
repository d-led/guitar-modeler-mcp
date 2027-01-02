package nux

import (
	"fmt"
	"os"

	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
)

// The Plug Pro family units that exchange presets as a QR link (the Mighty 40
// MKII) carry the family's 113-byte payload in the shared MightyAmp frame. This
// tool writes that link into a .nuxqr text file, so any QR generator turns the
// file back into the code the app scans.
const (
	// qrIDPro is the QR unit id the MightyAmp app reads for the Plug Pro and
	// the Space; the two share the id and the payload.
	qrIDPro = 15
	// qrID40 is the Mighty 40 MKII's unit id.
	qrID40 = 22
)

// QRText renders a preset as the link a QR code carries, stamped with the
// unit's id.
func QRText(m Model, p Preset) string {
	return LinkText(m.QRID, p.Marshal()[:patchSlice])
}

// ParseQR reads a preset out of a QR link and names the unit the link carries.
func ParseQR(text string) (Preset, Model, error) {
	id, payload, err := ParseLink(text)
	if err != nil {
		return Preset{}, Model{}, err
	}
	unit, ok := ModelByQRID(id)
	if !ok {
		return Preset{}, Model{}, fmt.Errorf("MightyAmp link names unit id %d, which this tool has no unit for", id)
	}
	if len(payload) != patchSlice {
		return Preset{}, Model{}, fmt.Errorf("MightyAmp link carries %d payload bytes, want %d", len(payload), patchSlice)
	}
	preset, err := unmarshalLinkPayload(payload)
	if err != nil {
		return Preset{}, Model{}, err
	}
	return preset, unit, nil
}

// unmarshalLinkPayload reads the 113 link bytes into the preset's 128.
func unmarshalLinkPayload(payload []byte) (Preset, error) {
	data := make([]byte, NumBytes)
	copy(data, payload)
	return Unmarshal(data)
}

// WriteQRFile writes the preset as the QR link the unit stamps.
func WriteQRFile(path string, m Model, p Preset) error {
	return fileutil.WriteFile(path, []byte(QRText(m, p)))
}

// WriteFor writes a preset the way its unit takes it: the QR link for a unit
// that exchanges links (the Mighty 40 MKII), the MightyAmp patch container for
// the units that read the shared 8404-byte file.
func WriteFor(path string, m Model, p Preset) error {
	if m.QRFile() {
		return WriteQRFile(path, m, p)
	}
	return WritePatchFile(path, p)
}

// ReadQRFile reads a QR link file and returns the preset with the unit the
// link names.
func ReadQRFile(path string) (Preset, Model, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- the caller names the preset to read
	if err != nil {
		return Preset{}, Model{}, err
	}
	return ParseQR(string(data))
}

// ModelByQRID returns the unit a QR link's first byte names.
func ModelByQRID(id byte) (Model, bool) {
	for _, m := range models {
		if m.QRID == id {
			return m, true
		}
	}
	return Model{}, false
}
