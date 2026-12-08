// Package devices is the one registry of supported devices: their ids, display
// names, whether they exchange preset files, and how they address presets. The
// CLI and the MCP device_list both read it, so the two surfaces cannot disagree
// about which devices exist or in what order they are listed.
package devices

import (
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/mooer"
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
}

// All lists every supported device, in the order the CLI and device_list show
// them: the Gigboard first, then each backend's own models.
func All() []Info {
	list := []Info{{Name: "gigboard", Description: "HeadRush Gigboard", FileExchange: true, FileExt: ".rig"}}
	for _, m := range mooer.Models() {
		info := Info{
			Name: m.Name, Description: m.Display, FileExchange: m.FileExchange, FileExt: m.FileExt,
			Banks: m.Banks, PositionsPerBank: m.PositionsPerBank,
		}
		info.PresetCount = info.Banks * info.PositionsPerBank
		list = append(list, info)
	}
	w := waza.Default()
	list = append(list, Info{Name: w.Name, Description: w.Display, FileExchange: w.FileExchange, FileExt: w.FileExt})
	for _, t := range thr.Models() {
		list = append(list, Info{Name: t.Name, Description: t.Display, FileExchange: t.FileExchange, FileExt: t.FileExt})
	}
	for _, g := range gp200.Models() {
		list = append(list, Info{Name: g.Name, Description: g.Display, FileExchange: g.FileExchange, FileExt: g.FileExt})
	}
	q := qc.Default()
	list = append(list, Info{Name: q.Name, Description: q.Display, FileExchange: q.FileExchange, FileExt: q.FileExt})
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
