package nuxmk2

import (
	"encoding/base64"
	"path/filepath"
	"strings"
	"testing"
)

// A preset written as a QR link reads back as the same preset, and the link
// names the unit that stamped it.
func TestAPresetRoundTripsThroughItsQRCode(t *testing.T) {
	p := New()
	p.Heads[headIndex(t, HeadEFX)] = HeadState{Model: 5, On: true}
	p.Level = 64

	for _, m := range Models() {
		text := QRText(m, p)
		if !strings.HasPrefix(text, QRPrefix) {
			t.Fatalf("the link is %q, want it to start with %s", text, QRPrefix)
		}
		back, unit, err := ParseQR(text)
		if err != nil {
			t.Fatalf("ParseQR: %v", err)
		}
		if unit.Name != m.Name {
			t.Errorf("the link names %s, stamped %s", unit.Name, m.Name)
		}
		if back.Heads != p.Heads || back.Level != p.Level {
			t.Errorf("%s: the preset came back as %+v, wrote %+v", m.Display, back.Heads, p.Heads)
		}
	}
}

// A link that a person pasted out of a message still reads, whatever sits
// around it.
func TestALinkIsFoundInsideTheTextThatCarriesIt(t *testing.T) {
	m := Default()
	text := "try this patch: " + QRText(m, New()) + " (from the forum)"
	if _, unit, err := ParseQR(text); err != nil || unit.Name != m.Name {
		t.Errorf("a link in surrounding text read as %q, %v", unit.Name, err)
	}
}

// The link carries the unit id, the format version and the 113-byte payload,
// which is what the app's QR reader walks through.
func TestTheLinkCarriesTheUnitIdTheVersionAndThePayload(t *testing.T) {
	m, _ := ModelByName("mighty8btmk2")
	payload, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(QRText(m, New()), QRPrefix))
	if err != nil {
		t.Fatalf("the link's payload is not base64: %v", err)
	}
	if len(payload) != 2+NumBytes {
		t.Fatalf("the link carries %d bytes, want 2 + %d", len(payload), NumBytes)
	}
	if payload[0] != qrID8BTMk2 {
		t.Errorf("the link's unit byte is 0x%02X, want 0x14", payload[0])
	}
	if payload[1] != 1 {
		t.Errorf("the link's version byte is %d, want 1", payload[1])
	}
}

// A link this tool cannot read says so: another scheme, another unit, another
// format version or a payload of the wrong size.
func TestALinkThisToolCannotReadIsRefused(t *testing.T) {
	good := QRText(Default(), New())
	cases := map[string]string{
		"another scheme":  "https://example.com/patch",
		"not base64":      QRPrefix + "!!!",
		"another unit":    QRPrefix + base64.StdEncoding.EncodeToString([]byte{0x7f, 1}),
		"another version": QRPrefix + base64.StdEncoding.EncodeToString(append([]byte{qrIDLiteMk2, 2}, make([]byte, NumBytes)...)),
		"short payload":   QRPrefix + base64.StdEncoding.EncodeToString([]byte{qrIDLiteMk2, 1, 0}),
		"no unit byte":    QRPrefix + base64.StdEncoding.EncodeToString([]byte{qrIDLiteMk2}),
	}
	for name, text := range cases {
		if _, _, err := ParseQR(text); err == nil {
			t.Errorf("%s was read as a MKII preset", name)
		}
	}
	if _, _, err := ParseQR(good); err != nil {
		t.Fatalf("a good link was refused: %v", err)
	}
}

// A patch file on disk is the link itself, so the app's reader takes the file
// as it stands.
func TestAPatchFileIsTheLinkItself(t *testing.T) {
	path := filepath.Join(t.TempDir(), "patch"+Default().FileExt)
	want := New()
	want.Level = 42
	if err := WriteFile(path, Default(), want); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	got, unit, err := ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if unit.Name != Default().Name {
		t.Errorf("the file names %s, wrote it for %s", unit.Name, Default().Name)
	}
	if got.Level != 42 {
		t.Errorf("the level read back as %d, wrote 42", got.Level)
	}
}
