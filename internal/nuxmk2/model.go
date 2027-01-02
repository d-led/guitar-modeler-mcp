// Package nuxmk2 is the device backend for the NUX Mighty Lite MKII and
// Mighty 8BT MKII — the "Mighty Amp" modelling units of the Mighty family.
//
// Both units write one preset payload: the 113 bytes a nux://MightyAmp: QR
// link carries, in the same byte layout the Mighty Plug Pro's payload uses
// (head bytes, parameter slot groups, patch level at byte 84). What differs is
// the model list: the units run the Mighty's shared amplifier and cabinet
// models (see internal/nux) with effect sets of their own, seven fixed chain
// blocks and no reorderable chain.
package nuxmk2

import "github.com/d-led/guitar-modeler-mcp/internal/device"

// Model describes one NUX Mighty Amp unit that writes the MKII payload.
type Model struct {
	// Name is the stable identifier, e.g. "mightylitemk2".
	Name string `json:"name"`
	// Display is the human-readable name, e.g. "NUX Mighty Lite MKII".
	Display string `json:"display"`
	// FileExchange reports whether the unit exchanges preset files (the
	// nux://MightyAmp: QR link this tool writes as a text file).
	FileExchange bool `json:"file_exchange"`
	// FileExt is the extension the QR link is written with.
	FileExt string `json:"file_ext,omitempty"`
	// QRID is the unit id the QR link carries in its first byte. Each unit
	// reads either id — a Lite MKII accepts an 8BT MKII preset and the other
	// way round — so the id names the unit that wrote the link, not a limit.
	QRID byte `json:"qr_id,omitempty"`
}

// models is the registry of supported Mighty Amp units, in display order.
var models = []Model{
	{Name: "mightylitemk2", Display: "NUX Mighty Lite MKII", FileExchange: true, FileExt: ".nuxqr", QRID: qrIDLiteMk2},
	{Name: "mighty8btmk2", Display: "NUX Mighty 8BT MKII", FileExchange: true, FileExt: ".nuxqr", QRID: qrID8BTMk2},
}

// Models returns the supported Mighty Amp units.
func Models() []Model {
	return append([]Model(nil), models...)
}

// ModelByName returns the unit with the given identifier, matching
// case-insensitively against both the stable name and the display name.
func ModelByName(name string) (Model, bool) {
	return device.FindByName(models, name, func(m Model) (string, string) { return m.Name, m.Display })
}

// Default returns the canonical Mighty Amp unit used for cross-device mapping.
func Default() Model {
	m, _ := ModelByName("mightylitemk2")
	return m
}

// ModelByQRID returns the unit a QR link's first byte names. Both units read
// either id, so an id the family does not know answers false.
func ModelByQRID(id byte) (Model, bool) {
	for _, m := range models {
		if m.QRID == id {
			return m, true
		}
	}
	return Model{}, false
}
