// Package devices is the one registry of supported devices: their ids, display
// names, whether they exchange preset files, and how they address presets. The
// CLI and the MCP device_list both read it, so the two surfaces cannot disagree
// about which devices exist or in what order they are listed.
package devices

import (
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/mooer"
	"github.com/d-led/guitar-modeler-mcp/internal/nux"
	"github.com/d-led/guitar-modeler-mcp/internal/nuxmk2"
	"github.com/d-led/guitar-modeler-mcp/internal/qc"
	"github.com/d-led/guitar-modeler-mcp/internal/thr"
	"github.com/d-led/guitar-modeler-mcp/internal/waza"
)

// Info describes one supported device the way both surfaces report it.
type Info struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	FileExchange bool   `json:"file_exchange"`
	FileExt      string `json:"file_ext,omitempty"`
	// Banks and PositionsPerBank are set on a device that files its presets as
	// bank + position (the GE100 Pro's 01A..50C); PresetCount is their product.
	Banks            int `json:"banks,omitempty"`
	PositionsPerBank int `json:"positions_per_bank,omitempty"`
	PresetCount      int `json:"preset_count,omitempty"`
	// Note is what the device's catalog is known to leave out, when it is partial.
	// A draft for that device says so, or its own notes claim the device has no
	// model it merely never listed.
	Note string `json:"note,omitempty"`
	// FixedChain says the preset has one slot per block, so the same model cannot
	// stand in two places - which is what every writer here refuses a second block
	// for. The Gigboard's eleven chain slots are free.
	FixedChain bool `json:"fixed_chain,omitempty"`
}

// All lists every supported device, in the order the CLI and device_list show
// them: the Gigboard first, then each backend's own models.
func All() []Info {
	list := []Info{{Name: "gigboard", Description: "HeadRush Gigboard", FileExchange: true, FileExt: ".rig"}}
	for _, m := range mooer.Models() {
		info := Info{
			Name: m.Name, Description: m.Display, FileExchange: m.FileExchange, FileExt: m.FileExt,
			Banks: m.Banks, PositionsPerBank: m.PositionsPerBank, FixedChain: true,
		}
		info.PresetCount = info.Banks * info.PositionsPerBank
		list = append(list, info)
	}
	w := waza.Default()
	list = append(list, Info{Name: w.Name, Description: w.Display, FileExchange: w.FileExchange, FileExt: w.FileExt, FixedChain: true})
	for _, t := range thr.Models() {
		list = append(list, Info{Name: t.Name, Description: t.Display, FileExchange: t.FileExchange, FileExt: t.FileExt, Note: t.Note, FixedChain: true})
	}
	for _, g := range gp200.Models() {
		list = append(list, Info{Name: g.Name, Description: g.Display, FileExchange: g.FileExchange, FileExt: g.FileExt, FixedChain: true})
	}
	for _, n := range nux.Models() {
		list = append(list, Info{Name: n.Name, Description: n.Display, FileExchange: n.FileExchange, FileExt: n.FileExt, FixedChain: true})
	}
	for _, n := range nuxmk2.Models() {
		list = append(list, Info{Name: n.Name, Description: n.Display, FileExchange: n.FileExchange, FileExt: n.FileExt, FixedChain: true})
	}
	q := qc.Default()
	list = append(list, Info{Name: q.Name, Description: q.Display, FileExchange: q.FileExchange, FileExt: q.FileExt, FixedChain: true})
	return list
}

// Describe is the device's proper name, for a report that should say "Yamaha
// THR-II" rather than "thr". An unknown name is returned as it came in, so a
// caller never gets an empty label.
func Describe(name string) string {
	for _, info := range All() {
		if strings.EqualFold(info.Name, name) {
			return info.Description
		}
	}
	return name
}

// The families a preset file is written as, spelled the way the writer names
// them. A model's family is the writer that takes it; the model inside it is the
// layout that writer uses.
const (
	FamilyGigboard = "gigboard"
	FamilyMooer    = "mooer"
	FamilyGP200    = "gp200"
	FamilyTHR      = "thr"
	FamilyWaza     = "wazaair"
	FamilyQC       = "quad-cortex"
	// FamilyNUX is the NUX Mighty family: one preset payload, two units.
	FamilyNUX = "nux"
	// FamilyNUXMK2 is the Mighty Amp family: the Lite MKII and the 8BT
	// MKII share one 113-byte payload a QR link carries.
	FamilyNUXMK2 = "nux-mk2"
)

// Note is what the device's catalog is known to leave out, or "" when it lists the
// whole set.
func Note(name string) string {
	named := ID(name)
	for _, info := range All() {
		if strings.EqualFold(info.Name, named) {
			return info.Note
		}
	}
	return ""
}

// FixedChain reports whether the device's preset has one slot per block, so the
// same model cannot stand in two places. A device this registry does not know - a
// neutral draft, say - answers false, because nothing here can claim it cannot.
func FixedChain(name string) bool {
	named := ID(name)
	for _, info := range All() {
		if strings.EqualFold(info.Name, named) {
			return info.FixedChain
		}
	}
	return false
}

// ID is the device id a person named: an id ("gp200"), a family ("mooer") or the
// display name the tool prints ("Valeton GP-200"). A person repeats what the tool
// tells them, so a display name has to work wherever a device is asked for. A
// name the registry does not know comes back trimmed, so the writer refuses it
// with its own list of targets rather than this echoing a decision it cannot make.
func ID(name string) string {
	trimmed := strings.TrimSpace(name)
	for _, info := range All() {
		if strings.EqualFold(info.Description, trimmed) {
			return info.Name
		}
	}
	return trimmed
}

// Family resolves any name this tool lists - a family ("mooer") or a model that
// `guitar-modeler-mcp device list` offers ("ge100pro") - into the family its file is written as
// and the model within it, which is "" for a family that has one unit. Drafting
// accepts either, so writing must too, or a draft promises a file it then refuses
// to make.
func Family(name string) (family, model string, ok bool) {
	trimmed := ID(name)
	if family, model, ok := modelFamily(trimmed); ok {
		return family, model, true
	}
	for _, family := range families {
		if strings.EqualFold(family, trimmed) {
			return family, "", true
		}
	}
	return "", "", false
}

// families are every family id the registry knows, in the order they are listed.
var families = []string{
	FamilyGigboard, FamilyMooer, FamilyGP200, FamilyTHR, FamilyWaza, FamilyQC, FamilyNUX, FamilyNUXMK2,
}

// modelFamily resolves a model id the registry lists to its family: the
// per-model families (a Mooer model, a GP-200 model, a THR unit, a NUX Mighty
// unit) name their units one by one.
func modelFamily(name string) (family, model string, ok bool) {
	for _, m := range modelIDs() {
		if strings.EqualFold(m.name, name) {
			return m.family, m.name, true
		}
	}
	return "", "", false
}

// familyModel is one unit of a per-model family.
type familyModel struct {
	family string
	name   string
}

// modelIDs is every unit of the per-model families, as the registry lists them.
func modelIDs() []familyModel {
	var out []familyModel
	for _, m := range mooer.Models() {
		out = append(out, familyModel{FamilyMooer, m.Name})
	}
	for _, g := range gp200.Models() {
		out = append(out, familyModel{FamilyGP200, g.Name})
	}
	for _, t := range thr.Models() {
		out = append(out, familyModel{FamilyTHR, t.Name})
	}
	for _, n := range nux.Models() {
		out = append(out, familyModel{FamilyNUX, n.Name})
	}
	for _, n := range nuxmk2.Models() {
		out = append(out, familyModel{FamilyNUXMK2, n.Name})
	}
	return out
}

// TakesPresetFile reports whether the device a person named writes a preset file
// of its own. The model wins over the family it belongs to, so "thr" with
// "thr10" is the legacy unit and takes none. A name the registry does not know
// counts as a device that takes one, and the writer refuses it with its own list
// of targets rather than this echoing a decision it cannot make.
func TakesPresetFile(name, model string) bool {
	for _, candidate := range []string{model, name} {
		for _, info := range All() {
			if strings.EqualFold(info.Name, strings.TrimSpace(candidate)) {
				return info.FileExchange
			}
		}
	}
	return true
}

// WriteTarget resolves a device a person named - a family, or a model id that All
// lists - into the family a preset is written as and the model within it. An
// explicit model wins over the one an id implies, and a name nobody knows is
// passed through unchanged, so the writer refuses it with its own list of targets
// rather than this echoing a decision it cannot make.
func WriteTarget(name, model string) (family, writeModel string) {
	resolved, implied, ok := Family(name)
	if !ok {
		return name, model
	}
	if strings.TrimSpace(model) != "" {
		return resolved, model
	}
	return resolved, implied
}
