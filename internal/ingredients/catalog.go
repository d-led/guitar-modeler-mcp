package ingredients

import (
	"fmt"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/mooer"
)

// CatalogOf is the catalog a preset file's own models belong to, which is not
// always the name the file's extension gives: a Mooer family names several units
// with catalogs of their own, and the file's layout says which one it came off.
//
// Every entrance reads this from here, so a harvest through the CLI and a harvest
// through the tool place the models against the same catalog.
func CatalogOf(source, path string) (string, error) {
	if !strings.EqualFold(strings.TrimSpace(source), "mooer") {
		return source, nil
	}
	detected, err := mooer.DetectMOFile(path)
	if err != nil {
		return "", fmt.Errorf("read which Mooer model this file belongs to: %w", err)
	}
	return detected.Model.Name, nil
}
