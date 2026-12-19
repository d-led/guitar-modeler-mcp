package usb

import (
	"errors"
	"os"
	"path/filepath"
)

// cachedSymbolTable looks for the symbol table THR Remote ships or caches.
// Newer firmware has a defect that can return only the last frame of a symbol
// table request; the cached table still carries the same CRC-32 key.
func cachedSymbolTable() ([]byte, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	candidates := []string{
		filepath.Join(home, "Library", "Application Support", "CachedTHRSymbolTable"),
		"/Applications/THR Remote.app/Contents/Resources/Y2MainSymTab.dat",
	}
	for _, path := range candidates {
		data, err := os.ReadFile(path) // #nosec G304 -- fixed, tool-owned cache paths
		if err != nil {
			continue
		}
		if _, err := ParseSymbolTable(data); err != nil {
			continue
		}
		return data, nil
	}
	return nil, errors.New("no cached THR symbol table found")
}
