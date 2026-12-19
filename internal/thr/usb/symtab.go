package usb

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
)

// SymbolTable is the THR-II's firmware-specific key table. It is downloaded
// from the amp (or read from the copy THR Remote caches) and maps symbol names
// to the 16-bit keys the patch dump uses. The CRC-32 of the whole table is the
// magic key that activates the amp's SysEx control interface.
type SymbolTable struct {
	raw   []byte
	names []string
	keys  map[string]uint16
}

// ParseSymbolTable decodes the table's fixed header (symbol count, byte
// length), the 373 12-byte descriptor records, and the NUL-terminated names
// that follow them. A symbol's key is its index in the table.
func ParseSymbolTable(raw []byte) (*SymbolTable, error) {
	if len(raw) < 8 {
		return nil, fmt.Errorf("symbol table too short (%d bytes)", len(raw))
	}
	count := binary.LittleEndian.Uint32(raw[0:4])
	size := binary.LittleEndian.Uint32(raw[4:8])
	if count == 0 || count > 0xffff {
		return nil, fmt.Errorf("symbol table count %d out of range", count)
	}
	if int(size) != len(raw) {
		return nil, fmt.Errorf("symbol table says %d bytes, got %d", size, len(raw))
	}
	namesStart := 8 + int(count)*12
	if namesStart > len(raw) {
		return nil, fmt.Errorf("symbol table records exceed the table length")
	}

	names := make([]string, count)
	keys := make(map[string]uint16, count)
	for i := 0; i < int(count); i++ {
		entry := raw[8+i*12 : 8+(i+1)*12]
		off := binary.LittleEndian.Uint32(entry[0:4])
		length := binary.LittleEndian.Uint32(entry[8:12])
		start := namesStart + int(off)
		end := start + int(length)
		if start > len(raw) || end > len(raw) {
			return nil, fmt.Errorf("symbol %d name out of range", i)
		}
		name := raw[start:end]
		if idx := bytes.IndexByte(name, 0); idx >= 0 {
			name = name[:idx]
		}
		names[i] = string(name)
		keys[names[i]] = uint16(i) //nolint:gosec // count is capped at 0xffff above
	}
	return &SymbolTable{raw: raw, names: names, keys: keys}, nil
}

// Key returns the device key for a symbol name.
func (s *SymbolTable) Key(name string) (uint16, bool) {
	k, ok := s.keys[name]
	return k, ok
}

// Count is the number of symbols in the table.
func (s *SymbolTable) Count() int { return len(s.names) }

// Raw returns the table bytes as received.
func (s *SymbolTable) Raw() []byte { return s.raw }

// MagicKey is the activation key for the symbol table: the IEEE CRC-32 of the
// table bytes.
func MagicKey(symtab []byte) uint32 {
	return crc32.ChecksumIEEE(symtab)
}
