// Package nuxcard draws the printable setup card of any NUX preset file this
// tool supports, whichever of the two Mighty families wrote it: the QR-link
// payload of a MKII unit and a Plug Pro's patch container are the same 113
// bytes, and only the model list behind them is the unit's own.
package nuxcard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/nux"
	"github.com/d-led/guitar-modeler-mcp/internal/nuxmk2"
)

// Card is a rendered setup card: the unit it was drawn for and the HTML.
type Card struct {
	Unit string
	HTML string
}

// ForFile renders the card of a preset file. A QR link says which unit wrote
// it; a MightyAmp patch container does not, so model names the unit for it.
func ForFile(path, model, note string) (Card, error) {
	if strings.EqualFold(filepath.Ext(path), ".nuxqr") {
		return qrCard(path, note)
	}
	unit, preset, err := patchAndUnit(model, path)
	if err != nil {
		return Card{}, err
	}
	return Card{Unit: unit.Display, HTML: nux.SetupCardHTML(unit.Tables(), unit, preset, note)}, nil
}

// qrCard reads a QR link and draws the card its unit's own tables make.
func qrCard(path, note string) (Card, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- the caller names the preset to read
	if err != nil {
		return Card{}, err
	}
	id, payload, err := nux.ParseLink(string(data))
	if err != nil {
		return Card{}, err
	}
	if unit, ok := nuxmk2.ModelByQRID(id); ok {
		return mk2Card(unit, payload, title(path), note)
	}
	unit, ok := nux.ModelByQRID(id)
	if !ok {
		return Card{}, fmt.Errorf("the link names unit id %d, which this tool has no unit for", id)
	}
	padded := make([]byte, nux.NumBytes)
	copy(padded, payload)
	preset, err := nux.Unmarshal(padded)
	if err != nil {
		return Card{}, err
	}
	return Card{Unit: unit.Display, HTML: nux.SetupCardHTML(unit.Tables(), unit, preset, note)}, nil
}

// mk2Card draws the MKII pair's card from the link's payload.
func mk2Card(unit nuxmk2.Model, payload []byte, title, note string) (Card, error) {
	preset, err := nuxmk2.Unmarshal(payload)
	if err != nil {
		return Card{}, err
	}
	return Card{Unit: unit.Display, HTML: nuxmk2.SetupCardHTML(unit, preset, title, note)}, nil
}

// patchAndUnit reads a MightyAmp patch container and the unit a name picks.
func patchAndUnit(modelFlag, path string) (nux.Model, nux.Preset, error) {
	preset, err := nux.ReadFile(path)
	if err != nil {
		return nux.Model{}, nux.Preset{}, err
	}
	if modelFlag == "" {
		return nux.Model{}, nux.Preset{}, fmt.Errorf("a %s patch does not carry its unit: name it with --model", filepath.Ext(path))
	}
	unit, ok := nux.ModelByName(modelFlag)
	if !ok {
		return nux.Model{}, nux.Preset{}, fmt.Errorf("unknown NUX Mighty unit %q", modelFlag)
	}
	return unit, preset, nil
}

// title is the file's own name: a MKII payload carries no preset name.
func title(path string) string {
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}
