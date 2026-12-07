package xchange

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
)

// ReadFile reads a preset written by WriteFile. A file this build cannot read -
// another version, or not a preset at all - is an error rather than a partly
// filled preset.
func ReadFile(path string) (Preset, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- the caller names the preset to read
	if err != nil {
		return Preset{}, err
	}
	var p Preset
	if err := json.Unmarshal(data, &p); err != nil {
		return Preset{}, fmt.Errorf("%s is not an intermediate representation: %w", path, err)
	}
	if err := p.Validate(); err != nil {
		return Preset{}, fmt.Errorf("%s: %w", path, err)
	}
	return p, nil
}

// WriteFile writes the preset as indented JSON, refusing one that would not read
// back: a sketch that cannot be translated later is not worth keeping.
func WriteFile(path string, p Preset) error {
	if err := p.Validate(); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return fileutil.WriteFile(path, append(data, '\n'))
}
