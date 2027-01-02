package nux

import (
	"encoding/base64"
	"fmt"
	"strings"
)

// The MightyAmp app exchanges a preset as a QR link: the prefix below followed
// by base64 of the unit id, the link format version and the preset payload.
// Every Mighty unit writes that frame; what the payload behind it holds is the
// unit family's own business.
const (
	// QRPrefix is the link scheme the app recognises.
	QRPrefix = "nux://MightyAmp:"
	// QRVersion is the link format version every Mighty QR payload is.
	QRVersion = 1
)

// LinkText renders a preset payload as the link a QR code carries, stamped
// with the unit's id.
func LinkText(unitID byte, payload []byte) string {
	return QRPrefix + base64.StdEncoding.EncodeToString(append([]byte{unitID, QRVersion}, payload...))
}

// ParseLink reads the frame of a QR link: the unit id it names and the payload
// behind the version byte. The rest of the scanned text is ignored, so a link
// pasted out of a message still reads.
func ParseLink(text string) (byte, []byte, error) {
	encoded, ok := linkBase64(text)
	if !ok {
		return 0, nil, fmt.Errorf("not a NUX MightyAmp link (want %s…)", QRPrefix)
	}
	link, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return 0, nil, fmt.Errorf("MightyAmp link payload: %w", err)
	}
	if len(link) < 2 {
		return 0, nil, fmt.Errorf("MightyAmp link is %d bytes, want at least 2 (unit id and version)", len(link))
	}
	if link[1] != QRVersion {
		return 0, nil, fmt.Errorf("MightyAmp link is format version %d, want %d", link[1], QRVersion)
	}
	return link[0], link[2:], nil
}

// linkBase64 returns the base64 run the link ends at.
func linkBase64(text string) (string, bool) {
	at := strings.Index(text, QRPrefix)
	if at < 0 {
		return "", false
	}
	encoded := text[at+len(QRPrefix):]
	if end := strings.IndexFunc(encoded, func(r rune) bool { return !isBase64Rune(r) }); end >= 0 {
		encoded = encoded[:end]
	}
	return encoded, true
}

// isBase64Rune reports whether a rune belongs to a base64 payload: the link
// ends where the payload does.
func isBase64Rune(r rune) bool {
	return r == '+' || r == '/' || r == '=' ||
		(r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
}
