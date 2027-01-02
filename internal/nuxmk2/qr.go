package nuxmk2

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
)

// A MKII patch travels as the link the MightyAmp app reads out of a QR code:
// nux://MightyAmp: followed by base64 of the unit id, the link format version
// and the 113-byte preset payload. This tool writes that link into a .nuxqr
// text file, which is the whole of the patch — any QR generator turns it back
// into the code the app scans.
const (
	// QRPrefix is the link scheme the app recognises.
	QRPrefix = "nux://MightyAmp:"
	// qrVersion is the link format version this payload layout is; the units
	// accept version 1.
	qrVersion = 1
	// The unit ids the link's first byte carries: the Lite MKII and the
	// Mighty 8BT MKII. Each unit accepts either id.
	qrIDLiteMk2 = 0x13
	qrID8BTMk2  = 0x14
)

// QRText renders a preset as the link QR code carries, stamped with the unit
// that wrote it.
func QRText(m Model, p Preset) string {
	payload := append([]byte{m.QRID, qrVersion}, p.Marshal()...)
	return QRPrefix + base64.StdEncoding.EncodeToString(payload)
}

// ParseQR reads a preset out of a QR link and names the unit the link carries.
// The rest of the scanned text is ignored, so a link pasted out of a message
// still reads.
func ParseQR(text string) (Preset, Model, error) {
	at := strings.Index(text, QRPrefix)
	if at < 0 {
		return Preset{}, Model{}, fmt.Errorf("not a NUX MightyAmp link (want %s…)", QRPrefix)
	}
	encoded := text[at+len(QRPrefix):]
	if end := strings.IndexFunc(encoded, func(r rune) bool { return !isBase64Rune(r) }); end >= 0 {
		encoded = encoded[:end]
	}
	payload, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return Preset{}, Model{}, fmt.Errorf("MightyAmp link payload: %w", err)
	}
	if len(payload) < 2 {
		return Preset{}, Model{}, fmt.Errorf("MightyAmp link is %d bytes, want at least 2 (unit id and version)", len(payload))
	}
	unit, ok := ModelByQRID(payload[0])
	if !ok {
		return Preset{}, Model{}, fmt.Errorf("MightyAmp link names unit 0x%02X, want the Lite MKII (0x13) or the 8BT MKII (0x14)", payload[0])
	}
	if payload[1] != qrVersion {
		return Preset{}, Model{}, fmt.Errorf("MightyAmp link is format version %d, want %d", payload[1], qrVersion)
	}
	preset, err := Unmarshal(payload[2:])
	if err != nil {
		return Preset{}, Model{}, err
	}
	return preset, unit, nil
}

// isBase64Rune reports whether a rune belongs to a base64 payload: the link
// ends where the payload does.
func isBase64Rune(r rune) bool {
	return r == '+' || r == '/' || r == '=' ||
		(r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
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
