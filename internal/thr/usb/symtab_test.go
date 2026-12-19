package usb

import (
	"encoding/binary"
	"hash/crc32"
	"testing"
)

// syntheticSymbolTable builds a table in the device's on-wire layout with the
// given symbol names; the key of each name is its index.
func syntheticSymbolTable(names ...string) []byte {
	const headerLen = 8
	const entryLen = 12
	namesStart := headerLen + len(names)*entryLen
	total := namesStart
	offsets := make([]uint32, len(names))
	var blob []byte
	for i, name := range names {
		offsets[i] = uint32(len(blob))
		blob = append(blob, name...)
		blob = append(blob, 0)
	}
	total += len(blob)

	raw := make([]byte, total)
	binary.LittleEndian.PutUint32(raw[0:4], uint32(len(names)))
	binary.LittleEndian.PutUint32(raw[4:8], uint32(total))
	for i, name := range names {
		entry := raw[headerLen+i*entryLen : headerLen+(i+1)*entryLen]
		binary.LittleEndian.PutUint32(entry[0:4], offsets[i])
		binary.LittleEndian.PutUint32(entry[4:8], 0)
		binary.LittleEndian.PutUint32(entry[8:12], uint32(len(name)+1))
	}
	copy(raw[namesStart:], blob)
	return raw
}

func TestParseSymbolTableMapsNamesToIndices(t *testing.T) {
	raw := syntheticSymbolTable("GuitarProc", "Amp", "MasterState")
	sym, err := ParseSymbolTable(raw)
	if err != nil {
		t.Fatalf("ParseSymbolTable: %v", err)
	}
	if sym.Count() != 3 {
		t.Fatalf("count = %d, want 3", sym.Count())
	}
	for name, want := range map[string]uint16{"GuitarProc": 0, "Amp": 1, "MasterState": 2} {
		got, ok := sym.Key(name)
		if !ok || got != want {
			t.Errorf("Key(%q) = %d (ok=%v), want %d", name, got, ok, want)
		}
	}
}

func TestParseSymbolTableRejectsACutOffTable(t *testing.T) {
	raw := syntheticSymbolTable("Amp", "MasterState")
	if _, err := ParseSymbolTable(raw[:len(raw)-3]); err == nil {
		t.Fatal("accepted a truncated symbol table")
	}
}

func TestMagicKeyIsTheTableCRC32(t *testing.T) {
	raw := syntheticSymbolTable("Amp", "MasterState")
	if got, want := MagicKey(raw), crc32.ChecksumIEEE(raw); got != want {
		t.Fatalf("MagicKey = 0x%08x, want 0x%08x", got, want)
	}
	if got := MagicKey([]byte("123456789")); got != 0xcbf43926 {
		t.Fatalf("MagicKey(123456789) = 0x%08x, want the IEEE CRC-32 check value 0xcbf43926", got)
	}
}
