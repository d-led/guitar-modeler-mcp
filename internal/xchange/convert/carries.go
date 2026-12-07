package convert

import (
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/mooer"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/gigboard"
	xgp200 "github.com/d-led/guitar-modeler-mcp/internal/xchange/gp200"
	xmooer "github.com/d-led/guitar-modeler-mcp/internal/xchange/mooer"
)

// Carries reports whether a device model's own knob takes a value as it stands.
// A chooser asks before it picks a model: the point of measuring a delay time is
// to set it, and a model whose time knob only offers note divisions would leave
// the module at its own default.
//
// Only a device whose writer checks values can answer; for the others this is
// false, so a chooser keeps the catalog's own order rather than guessing.
func Carries(device, model string, param xchange.Param) bool {
	switch strings.ToLower(strings.TrimSpace(device)) {
	case DeviceGigboard, "headrush":
		return gigboard.Carries(model, param)
	case DeviceGP200:
		return xgp200.Carries(model, param)
	}
	// A Mooer's catalogs are per model, so the device id is the model name and
	// the block name says which of its modules to ask.
	if m, ok := mooer.ModelByName(device); ok {
		return xmooer.Carries(m, model, param)
	}
	return false
}
