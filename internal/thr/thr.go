// Package thr is the device-specific backend for the Yamaha THR desktop amp
// series. It has no publicly documented preset file format, so the output is
// a printable setup card. The THR-II amp selector and effect lists come from
// Yamaha's official specs and manual; the "inspired by" real-amplifier names
// and the legacy THR10/THR10C/THR10X patches are community-sourced.
package thr

import (
	"fmt"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/device"
)

// Item is one selectable effect, with the real hardware it emulates (empty
// when not documented). The type is shared across the device backends.
type Item = device.Item

// AmpCell is one position of the amp selector. On the THR-II, Type is the
// selector group (CLEAN..FLAT) and Mode the variant (CLASSIC/BOUTIQUE/MODERN).
// On the legacy models the patches are flat, so Type and Mode are empty.
type AmpCell struct {
	Name        string `json:"name"`
	Type        string `json:"type,omitempty"`
	Mode        string `json:"mode,omitempty"`
	Description string `json:"description,omitempty"`
	InspiredBy  string `json:"inspired_by,omitempty"`
}

// Device describes one Yamaha THR model.
type Device struct {
	Name         string
	Display      string
	FileExchange bool
	FileExt      string
	// Note is shown on the setup card when the catalog is known to be partial.
	Note       string
	Chain      []string
	AmpTypes   []string
	AmpModes   []string
	Amps       []AmpCell
	Cabs       []Item
	Modulation []Item
	Echo       []Item
	Reverb     []Item
}

// Effect lists shared across the THR line (the two physical knobs).
var (
	thrModulation = device.Items(
		[2]string{"CHORUS", ""},
		[2]string{"FLANGER", ""},
		[2]string{"PHASER", ""},
		[2]string{"TREMOLO", ""},
	)
	thrEcho = device.Items(
		[2]string{"Tape", ""},
		[2]string{"Digital Delay", ""},
	)
	thrReverb = device.Items(
		[2]string{"Plate", ""},
		[2]string{"Hall", ""},
		[2]string{"Spring", ""},
		[2]string{"Room", ""},
	)
	// thrCabs is the THR-II cabinet list, ordered by the SpkSimType index the
	// preset stores (see cabSpkSimType in thrl6p.go), so a cabinet's position
	// here always matches the index the writer encodes. The list and the file
	// index share one source of truth and cannot drift apart.
	thrCabs = cabsByIndex()
)

// cabsByIndex returns the THR-II cabinets in SpkSimType order. The file index
// is the authoritative encoding; this slice is its display.
func cabsByIndex() []Item {
	out := make([]Item, len(cabSpkSimType))
	for name, id := range cabSpkSimType {
		out[id] = Item{Name: name}
	}
	return out
}

// ampGrid builds THR-II amp cells: name, type, mode, description, inspired-by.
func ampGrid(rows ...[5]string) []AmpCell {
	out := make([]AmpCell, len(rows))
	for i, r := range rows {
		out[i] = AmpCell{Name: r[0], Type: r[1], Mode: r[2], Description: r[3], InspiredBy: r[4]}
	}
	return out
}

func ampItems(rows ...[2]string) []AmpCell {
	out := make([]AmpCell, len(rows))
	for i, r := range rows {
		out[i] = AmpCell{Name: r[0], InspiredBy: r[1]}
	}
	return out
}

// thrII is the current generation (THR10II, THR30II, THR10II Wireless). The
// amp selector has eight groups, each with a CLASSIC/BOUTIQUE/MODERN variant.
// Presets exchange as .thrl6p JSON files (the L6Preset schema the THR Remote
// app reads and writes).
func thrII() Device {
	return Device{
		Name:         "thr",
		Display:      "Yamaha THR-II",
		FileExchange: true,
		FileExt:      ".thrl6p",
		Chain:        []string{"COMPRESSOR", "NOISE GATE", "AMP", "CAB", "MOD", "ECHO", "REVERB"},
		AmpTypes:     []string{"CLEAN", "CRUNCH", "LEAD", "HI GAIN", "SPECIAL", "BASS", "ACOUSTIC", "FLAT"},
		AmpModes:     []string{"CLASSIC", "BOUTIQUE", "MODERN"},
		Amps: ampGrid(
			[5]string{"CLEAN CLASSIC", "CLEAN", "CLASSIC", "A low-gain preamp for sparkling American-style cleans, with 6L6 tubes in the output stage for brightness and a strong midrange.", "Fender Twin Reverb / Deluxe Reverb"},
			[5]string{"CLEAN BOUTIQUE", "CLEAN", "BOUTIQUE", "A low-watt EL84 design; preamp gain thickens the cleans into bluesy overdrive.", "Fender Blues Junior"},
			[5]string{"CLEAN MODERN", "CLEAN", "MODERN", "A boutique, low-watt EL84 design that adds fullness and sustain; a great match for neck pickups.", "Dr. Z Carmen Ghia"},
			[5]string{"CRUNCH CLASSIC", "CRUNCH", "CLASSIC", "EL84 power tubes in a true Class-A configuration with a highly responsive EQ; inspired by British chime.", "Matchless DC30"},
			[5]string{"CRUNCH BOUTIQUE", "CRUNCH", "BOUTIQUE", "A mid-volume boutique design with 6550 power tubes; tight bass and a singing sustain.", "Vox AC30 & Matchless DC30"},
			[5]string{"CRUNCH MODERN", "CRUNCH", "MODERN", "A deceptively simple circuit with a single 12AX7 and EL84; full, no-frills and responsive to picking dynamics.", "Dr. Z Mini Z"},
			[5]string{"LEAD CLASSIC", "LEAD", "CLASSIC", "A low-gain preamp with an EL34 power section that breaks into classic British overdrive.", "Marshall Plexi / JCM800"},
			[5]string{"LEAD BOUTIQUE", "LEAD", "BOUTIQUE", "The Classic/Lead circuit modified for extra gain, a darker tone and scooped mids.", "Marshall 1987X Plexi"},
			[5]string{"LEAD MODERN", "LEAD", "MODERN", "Mid-to-high gain 'Brown sound' voicing with 12AX7 and 6L6 tubes; clean/crunch rock to saturated rhythm and leads.", "EVH 5150-III Channel 2 (Brown Sound)"},
			[5]string{"HI GAIN CLASSIC", "HI GAIN", "CLASSIC", "Powerful modern distortion that fills out as the high-gain preamp is pushed.", "Mesa/Boogie Dual Rectifier"},
			[5]string{"HI GAIN BOUTIQUE", "HI GAIN", "BOUTIQUE", "ECC83s into 6L6s for high gain with a highly responsive EQ; inspired by German engineering.", "Engl / Diezel"},
			[5]string{"HI GAIN MODERN", "HI GAIN", "MODERN", "A boosted Classic/Special amp with even more gain for aggressive rhythms or searing leads.", "EVH 5150-III (Channel 3)"},
			[5]string{"SPECIAL CLASSIC", "SPECIAL", "CLASSIC", "A high-gain design with 12AX7s into EL34s; the hot-rodded British sound that defined 1980s hard rock.", "Marshall JCM800"},
			[5]string{"SPECIAL BOUTIQUE", "SPECIAL", "BOUTIQUE", "Four 12AX7 preamp tubes into 6L6 output tubes; tight, fast tracking for crushing gain.", "Krank Krankenstein"},
			[5]string{"SPECIAL MODERN", "SPECIAL", "MODERN", "A classic overdrive circuit before the preamp tightens the lows and adds gain; ideal for extended-range guitars.", "EVH 5150 Stealth"},
			[5]string{"BASS CLASSIC", "BASS", "CLASSIC", "Woody, vintage tone with late breakup.", "Eden Terra Nova / Markbass Little Marcus"},
			[5]string{"BASS BOUTIQUE", "BASS", "BOUTIQUE", "Full, modern tone that breaks into a fuzz-like overdrive when pushed hard.", "Mesa/Boogie Subway Series"},
			[5]string{"BASS MODERN", "BASS", "MODERN", "Vintage voicing with early breakup; works well with bass or guitar.", "Marshall Bass"},
			[5]string{"ACOUSTIC CLASSIC", "ACOUSTIC", "CLASSIC", "Models the response of a boutique condenser microphone.", "Condenser studio microphone"},
			[5]string{"ACOUSTIC BOUTIQUE", "ACOUSTIC", "BOUTIQUE", "Models the response of a boutique tube microphone.", "Tube microphone"},
			[5]string{"ACOUSTIC MODERN", "ACOUSTIC", "MODERN", "Models the response of a boutique dynamic microphone.", "Dynamic instrument microphone"},
			[5]string{"FLAT CLASSIC", "FLAT", "CLASSIC", "A neutral tone with no amp or speaker modeling.", "FRFR bypass"},
			[5]string{"FLAT BOUTIQUE", "FLAT", "BOUTIQUE", "A neutral tone with no amp or speaker modeling and a slight bass boost.", "FRFR bypass (bass boost)"},
			[5]string{"FLAT MODERN", "FLAT", "MODERN", "A neutral tone with no amp or speaker modeling and a slight mid scoop.", "FRFR bypass (mid scoop)"},
		),
		Cabs:       thrCabs,
		Modulation: thrModulation,
		Echo:       thrEcho,
		Reverb:     thrReverb,
	}
}

// thr10, thr10c and thr10x are the legacy models. Their amp lists below are
// partial: they hold only the patches documented in the community reference,
// not the full factory set.
func thr10() Device {
	return Device{
		Name:         "thr10",
		Display:      "Yamaha THR10",
		FileExchange: false,
		Note:         "Partial amp list (community reference); not the full factory set.",
		Chain:        []string{"AMP", "MOD", "ECHO", "REVERB"},
		Amps: ampItems(
			[2]string{"Lead", "Marshall Plexi"},
			[2]string{"Modern", "Mesa/Boogie Rectifier-style high gain"},
			[2]string{"Brit Hi", "Marshall JCM800"},
		),
		Modulation: thrModulation,
		Echo:       thrEcho,
		Reverb:     thrReverb,
	}
}

func thr10c() Device {
	return Device{
		Name:         "thr10c",
		Display:      "Yamaha THR10C",
		FileExchange: false,
		Note:         "Partial amp list (community reference); not the full factory set.",
		Chain:        []string{"AMP", "MOD", "ECHO", "REVERB"},
		Amps: ampItems(
			[2]string{"Deluxe", "Fender Twin Reverb / Deluxe Reverb"},
			[2]string{"Class A", "Matchless DC30"},
			[2]string{"US Blues", "Fender Blues Jr."},
			[2]string{"Mini", "Dr. Z Mini Z"},
		),
		Modulation: thrModulation,
		Echo:       thrEcho,
		Reverb:     thrReverb,
	}
}

func thr10x() Device {
	return Device{
		Name:         "thr10x",
		Display:      "Yamaha THR10X",
		FileExchange: false,
		Note:         "Partial amp list (community reference); not the full factory set.",
		Chain:        []string{"AMP", "MOD", "ECHO", "REVERB"},
		Amps: ampItems(
			[2]string{"Brown 1", "Early Van Halen Marshall (Brown Sound)"},
			[2]string{"Southern Hi", "Dimebag Darrell-style high gain"},
			[2]string{"Brown 2", "EVH 5150 (later Van Halen)"},
		),
		Modulation: thrModulation,
		Echo:       thrEcho,
		Reverb:     thrReverb,
	}
}

// models is the registry of supported THR devices, in display order.
var models = []Device{thrII(), thr10(), thr10c(), thr10x()}

// Models returns the supported THR devices.
func Models() []Device {
	return models
}

// ModelByName returns the device with the given identifier, matching
// case-insensitively against the stable name or the display name.
func ModelByName(name string) (Device, bool) {
	return device.FindByName(models, name, func(d Device) (string, string) { return d.Name, d.Display })
}

// Default returns the canonical THR device (the THR-II).
func Default() Device {
	return thrII()
}

// Resolve canonicalises a Spec's selections to on-device names. The amp field
// matches a full cell name ("CLEAN CLASSIC"), a selector group alone (which
// resolves to the CLASSIC variant), or a substring of the "inspired by"
// description; it is required. The effect fields may be left empty ("off").
func (d Device) Resolve(s Spec) (Spec, error) {
	cell, err := d.resolveAmp(s.Amp)
	if err != nil {
		return s, err
	}
	s.Amp = cell.Name

	if s.Cab, err = d.resolveCab(s.Cab); err != nil {
		return s, err
	}
	if s.Mod, err = device.ResolveItem(d.Modulation, s.Mod, "modulation"); err != nil {
		return s, err
	}
	if s.Echo, err = device.ResolveItem(d.Echo, s.Echo, "echo"); err != nil {
		return s, err
	}
	if s.Reverb, err = device.ResolveItem(d.Reverb, s.Reverb, "reverb"); err != nil {
		return s, err
	}
	return s, nil
}

// resolveCab resolves the cabinet selection. It may be empty (no cabinet, as
// on the BASS/ACOUSTIC/FLAT amp types and the legacy models).
func (d Device) resolveCab(query string) (string, error) {
	if strings.TrimSpace(query) == "" {
		return "", nil
	}
	if len(d.Cabs) == 0 {
		return "", fmt.Errorf("this THR model has no selectable cabinet")
	}
	return device.ResolveItem(d.Cabs, query, "cabinet")
}

func (d Device) resolveAmp(query string) (AmpCell, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return AmpCell{}, fmt.Errorf("an amp is required")
	}
	qn := device.Norm(q)

	// Full cell name ("clean classic").
	if c, ok := d.ampByName(qn); ok {
		return c, nil
	}
	// Selector group alone ("clean" → the CLASSIC variant).
	if c, ok := d.ampBySelector(q); ok {
		return c, nil
	}
	// "Inspired by" substring ("twin reverb").
	if c, ok := d.ampByInspiredBy(qn); ok {
		return c, nil
	}
	return AmpCell{}, fmt.Errorf("no amp matches %q (see thr_catalog_list_amps)", query)
}

func (d Device) ampByName(qn string) (AmpCell, bool) {
	for _, c := range d.Amps {
		if device.Norm(c.Name) == qn {
			return c, true
		}
	}
	return AmpCell{}, false
}

func (d Device) ampBySelector(q string) (AmpCell, bool) {
	for _, c := range d.Amps {
		if c.Type != "" && strings.EqualFold(c.Type, q) && c.Mode == d.defaultMode() {
			return c, true
		}
	}
	return AmpCell{}, false
}

func (d Device) ampByInspiredBy(qn string) (AmpCell, bool) {
	for _, c := range d.Amps {
		if c.InspiredBy != "" && strings.Contains(device.Norm(c.InspiredBy), qn) {
			return c, true
		}
	}
	return AmpCell{}, false
}

func (d Device) defaultMode() string {
	if len(d.AmpModes) > 0 {
		return d.AmpModes[0]
	}
	return ""
}

// ampCell returns the amp cell for a canonical name.
// Cell is the amp cell the device carries under a model name. A caller that
// holds a preset rather than a choice needs it to say which hardware the amp
// stands for, which is what a mapping to another device pairs on.
func (d Device) Cell(name string) (AmpCell, bool) { return d.ampCell(name) }

func (d Device) ampCell(name string) (AmpCell, bool) {
	for _, c := range d.Amps {
		if strings.EqualFold(c.Name, name) {
			return c, true
		}
	}
	return AmpCell{}, false
}
