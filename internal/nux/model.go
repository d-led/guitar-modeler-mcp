// Package nux is the device backend for the NUX Mighty Plug Pro and Mighty
// Space. The two units share one 128-byte preset payload and one model
// catalog; they differ in the file extension MightyAmp uses for a shared
// patch (.mppropatch and .mspatch).
//
// The payload is a flat array: one head byte per block (model index, plus a
// bypass flag in bit 6), fixed parameter-slot groups per head, the patch
// level, the reorderable chain order in the LINK bytes, the preset name and
// the tempo. The tables in catalog_data.go say which byte holds which knob.
package nux

import "github.com/d-led/guitar-modeler-mcp/internal/device"

// Model describes one NUX Mighty unit that writes the shared preset payload.
type Model struct {
	// Name is the stable identifier, e.g. "mightyplugpro".
	Name string `json:"name"`
	// Display is the human-readable name, e.g. "NUX Mighty Plug Pro".
	Display string `json:"display"`
	// FileExchange reports whether the unit exchanges preset files (the
	// MightyAmp patch container).
	FileExchange bool `json:"file_exchange"`
	// FileExt is the patch container's extension for this unit.
	FileExt string `json:"file_ext,omitempty"`
	// QRID is the unit id the MightyAmp app's QR link carries in its first
	// byte, for a unit that exchanges presets as a QR link rather than a
	// MightyAmp patch container; 0 for a unit that writes the container.
	QRID byte `json:"qr_id,omitempty"`
}

// models is the registry of supported NUX Mighty units, in display order. The
// Mighty Space is a Mighty Plug Pro with a speaker: same payload, same
// catalog, a patch file of its own.
var models = []Model{
	{Name: "mightyplugpro", Display: "NUX Mighty Plug Pro", FileExchange: true, FileExt: ".mppropatch"},
	{Name: "mightyspace", Display: "NUX Mighty Space", FileExchange: true, FileExt: ".mspatch"},
	{Name: "mighty40mk2", Display: "NUX Mighty 40 MKII", FileExchange: true, FileExt: ".nuxqr", QRID: qrID40},
}

// Models returns the supported NUX Mighty units.
func Models() []Model {
	return append([]Model(nil), models...)
}

// ModelByName returns the model with the given identifier, matching
// case-insensitively against both the stable name and the display name.
func ModelByName(name string) (Model, bool) {
	return device.FindByName(models, name, func(m Model) (string, string) { return m.Name, m.Display })
}

// Default returns the canonical NUX Mighty unit used for cross-device mapping.
func Default() Model {
	m, _ := ModelByName("mightyplugpro")
	return m
}
