package gp200

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// A developer with the device can check the reader against one of their own
// presets without this project shipping somebody else's:
//
//	GP200_USER_PRESET=~/Downloads/tone.prst go test ./internal/gp200/
func TestDecodeUserPresetFromTheEnvironment(t *testing.T) {
	path := os.Getenv("GP200_USER_PRESET")
	if path == "" {
		t.Skip("set GP200_USER_PRESET to a preset exported from the device")
	}
	p, err := Unmarshal(mustRead(t, path))
	if err != nil {
		t.Fatalf("Unmarshal(%s): %v", path, err)
	}
	if p.PatchName == "" {
		t.Fatal("the preset carries no patch name")
	}
	if name := EffectName(p.Blocks[3].EffectID); name == "" {
		t.Fatalf("amp block effect %#x unresolved", p.Blocks[3].EffectID)
	}
}

// TestRoundTripReferencePresets cross-validates the codec against the MIT
// reference .prst fixtures from PRSTDecoder: a 1176-byte factory preset must
// re-encode to a valid 1224-byte file with a correct checksum.
func TestRoundTripReferencePresets(t *testing.T) {
	for _, name := range []string{"factory-50s-plexi.prst", "factory-wild-fruit.prst"} {
		t.Run(name, func(t *testing.T) {
			assertRoundTrips(t, filepath.Join("testdata", name))
		})
	}
}

// assertRoundTrips decodes one reference .prst and checks it round-trips: a
// 1224-byte user preset byte-for-byte, a 1176-byte factory preset into a valid
// 1224-byte file with a correct checksum.
func assertRoundTrips(t *testing.T, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	p, err := Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	out, err := p.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if len(data) == FileSizeUser {
		if !bytes.Equal(out, data) {
			t.Fatalf("user preset round-trip not byte-identical")
		}
		return
	}
	if len(out) != FileSizeUser {
		t.Fatalf("factory re-encode = %d bytes, want %d", len(out), FileSizeUser)
	}
	if string(out[0:4]) != magic {
		t.Fatalf("re-encoded magic = %q", out[0:4])
	}
	verifyChecksum(t, out)
}

// TestSyntheticMarshalValid builds a preset from scratch and checks the result
// is a valid 1224-byte user file with the canonical header and a valid checksum.
func TestSyntheticMarshalValid(t *testing.T) {
	p := New()
	p.PatchName = "Test Tone"
	out, err := p.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if len(out) != FileSizeUser {
		t.Fatalf("Marshal = %d bytes, want %d", len(out), FileSizeUser)
	}
	if string(out[0:4]) != magic {
		t.Fatalf("magic = %q", out[0:4])
	}
	if string(out[0x10:0x14]) != "2-PG" {
		t.Fatalf("device id = %q", out[0x10:0x14])
	}
	if string(out[0x28:0x2C]) != "MRAP" {
		t.Fatalf("MRAP marker = %q", out[0x28:0x2C])
	}
	verifyChecksum(t, out)
}

func verifyChecksum(t *testing.T, buf []byte) {
	t.Helper()
	var sum uint32
	for i := 0; i < offChecksum; i++ {
		sum += uint32(buf[i])
	}
	want := uint16(sum & 0xFFFF)
	got := uint16(buf[offChecksum])<<8 | uint16(buf[offChecksum+1])
	if got != want {
		t.Fatalf("checksum = %#04x, want %#04x", got, want)
	}
}

func mustRead(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}
