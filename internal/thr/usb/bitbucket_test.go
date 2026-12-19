package usb

import (
	"bytes"
	"testing"
)

func TestEnbucketMatchesTheDocumentedActivationKey(t *testing.T) {
	raw := []byte{0x72, 0xcd, 0x54, 0xdd}
	want := []byte{0x28, 0x72, 0x4d, 0x54, 0x5d, 0x00, 0x00, 0x00}
	if got := Enbucket(raw); !bytes.Equal(got, want) {
		t.Fatalf("Enbucket(%x) = %x, want %x", raw, got, want)
	}
	decoded, ok := Debucket(want, len(raw))
	if !ok || !bytes.Equal(decoded, raw) {
		t.Fatalf("Debucket = %x (ok=%v), want %x", decoded, ok, raw)
	}
}

func TestBitbucketRoundTripsEveryLength(t *testing.T) {
	raw := make([]byte, 40)
	for i := range raw {
		raw[i] = byte(i * 7) // includes high bits
	}
	for n := 1; n <= len(raw); n++ {
		encoded := Enbucket(raw[:n])
		if len(encoded)%8 != 0 {
			t.Fatalf("n=%d encoded length %d is not a multiple of 8", n, len(encoded))
		}
		got, ok := Debucket(encoded, n)
		if !ok || !bytes.Equal(got, raw[:n]) {
			t.Fatalf("n=%d round trip = %x (ok=%v), want %x", n, got, ok, raw[:n])
		}
	}
}
