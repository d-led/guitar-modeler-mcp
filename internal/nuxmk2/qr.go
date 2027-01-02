package nuxmk2

import (
	"fmt"
	"os"

	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
	"github.com/d-led/guitar-modeler-mcp/internal/nux"
)

// A MKII patch travels as the link the MightyAmp app reads out of a QR code:
// the shared MightyAmp frame around the 113-byte MKII payload. This tool writes
// that link into a .nuxqr text file, which is the whole of the patch — any QR
// generator turns it back into the code the app scans.
const (
	// QRPrefix is the link scheme the app recognises.
	QRPrefix = nux.QRPrefix
	// The unit ids the link's first byte carries: the Lite MKII and the
	// Mighty 8BT MKII. Each unit accepts either id.
	qrIDLiteMk2 = 0x13
	qrID8BTMk2  = 0x14
)

// QRText renders a preset as the link QR code carries, stamped with the unit
// that wrote it.
func QRText(m Model, p Preset) string {
	return nux.LinkText(m.QRID, p.Marshal())
}

// ParseQR reads a preset out of a QR link and names the unit the link carries.
func ParseQR(text string) (Preset, Model, error) {
	id, payload, err := nux.ParseLink(text)
	if err != nil {
		return Preset{}, Model{}, err
	}
	unit, ok := ModelByQRID(id)
	if !ok {
		return Preset{}, Model{}, fmt.Errorf("MightyAmp link names unit 0x%02X, want the Lite MKII (0x13) or the 8BT MKII (0x14)", id)
	}
	preset, err := Unmarshal(payload)
	if err != nil {
		return Preset{}, Model{}, err
	}
	return preset, unit, nil
}

// WriteFile writes the preset as the QR link the given unit stamps.
func WriteFile(path string, m Model, p Preset) error {
	return fileutil.WriteFile(path, []byte(QRText(m, p)))
}

// ReadFile reads a QR link file and returns the preset with the unit the link
// names.
func ReadFile(path string) (Preset, Model, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- the caller names the preset to read
	if err != nil {
		return Preset{}, Model{}, err
	}
	return ParseQR(string(data))
}
