package mooer

import (
	"fmt"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/device"
)

// ModuleOrder is the fixed signal-chain order of the device's nine modules.
// It is also the order the modules appear in a preset record on the wire.
var ModuleOrder = []string{"fx", "od", "amp", "cab", "ns", "eq", "mod", "delay", "reverb"}

// Item is one named model on a Mooer device: the on-device screen name and the
// real hardware it emulates (empty when not documented). The type is shared
// across the device backends.
type Item = device.Item

// Model describes one Mooer multi-effects device: its fixed module chain, its
// per-module model lists (in effect_type index order), and whether presets can
// be exchanged as files or must be reproduced by hand from a printable card.
type Model struct {
	// Name is the stable identifier, e.g. "ge200".
	Name string `json:"name"`
	// Display is the human-readable name, e.g. "Mooer GE200".
	Display string `json:"display"`
	// FileExchange reports whether presets can be transferred via a file. When
	// false the device has no USB preset transfer and a printable setup card is
	// the output instead.
	FileExchange bool `json:"file_exchange"`
	// FileExt is the preset file extension when FileExchange is true.
	FileExt string `json:"file_ext,omitempty"`
	// ModuleOrder is the fixed signal-chain order of the modules.
	ModuleOrder []string `json:"module_order"`
	// Banks and PositionsPerBank are how the device and its editor address a
	// preset: the GE100 Pro shows "01A" for the first preset of bank 1, and its
	// footswitches step through the positions of one bank. A device that numbers
	// its presets flat leaves both at zero.
	Banks            int `json:"banks,omitempty"`
	PositionsPerBank int `json:"positions_per_bank,omitempty"`
	// Amps is the amp list in effect_type index order.
	Amps []Item `json:"amps"`
	// Cabs is the cabinet list in effect_type index order.
	Cabs []Item `json:"cabs"`
	// Effects is each module's effect list in effect_type index order.
	Effects map[string][]Item `json:"effects"`
	// Knobs names the knobs the device really stores in a module, in wire order,
	// for the model its preset selects. It is nil for a device whose modules store
	// the shared preset's own knobs. The GE100 Pro's cab carries LOW CUT, HIGH CUT
	// and ROOM - none of them a field the neutral preset has - and its delay four
	// knobs where the shared record has six.
	Knobs func(module string, effect uint8) []string `json:"-"`
	// codec renders and reads this device's .mo files. It is set by the device's
	// own constructor and is not part of the catalog data.
	codec codec
}

// BankAddressed reports whether the device files its presets as a bank plus a
// position ("01A") rather than numbering them flat. A bank is the device's own
// way of holding a song's variations: its footswitches step through the
// positions of one bank.
func (m Model) BankAddressed() bool { return m.PositionsPerBank > 0 }

// presetPositions labels the positions within a bank the way the device does.
const presetPositions = "ABCD"

// PresetAddress renders a preset's bank and position the way the device and its
// editor show them, e.g. "01A" for the first preset of bank 1. It refuses an
// address the device has not got, so a design cannot be filed outside its banks.
func (m Model) PresetAddress(bank, position int) (string, error) {
	if !m.BankAddressed() {
		return "", fmt.Errorf("the %s has no bank addressing here: only a device that files presets as bank + position can hold a song's variations in a bank", m.Display)
	}
	if bank < 1 || bank > m.Banks {
		return "", fmt.Errorf("the %s has %d banks (1..%d), not bank %d", m.Display, m.Banks, m.Banks, bank)
	}
	if position < 0 || position >= m.PositionsPerBank {
		return "", fmt.Errorf("a bank of the %s holds %d presets (positions A..%c), not position %d",
			m.Display, m.PositionsPerBank, presetPositions[m.PositionsPerBank-1], position+1)
	}
	return fmt.Sprintf("%02d%c", bank, presetPositions[position]), nil
}

// BankSpan describes the device's preset addressing the way a report reads it,
// e.g. "50 banks of 3 (01A..50C)". It is empty for a device that numbers its
// presets flat.
func (m Model) BankSpan() string {
	if m.Banks == 0 || m.PositionsPerBank == 0 {
		return ""
	}
	first, _ := m.PresetAddress(1, 0)
	last, _ := m.PresetAddress(m.Banks, m.PositionsPerBank-1) // both sit inside the banks checked by PresetAddress
	return fmt.Sprintf("%d banks of %d (%s..%s)", m.Banks, m.PositionsPerBank, first, last)
}

// layout returns the codec this device's presets are read and written with. A
// Model that names no codec - the zero value, as tests and catalog-only models
// have - falls back to the GE150 family record layout, the one this package was
// built around.
func (m Model) layout() codec {
	if m.codec == nil {
		return recordCodec{}
	}
	return m.codec
}

// AmpName returns the amp model for an effect_type index, or "" when out of
// range.
func (m Model) AmpName(index uint8) string {
	return itemName(m.Amps, index)
}

// AmpIndex returns the effect_type index for a named amp model.
func (m Model) AmpIndex(name string) (uint8, bool) {
	return itemIndex(m.Amps, name)
}

// CabName returns the cab model for an effect_type index, or "" when out of
// range.
func (m Model) CabName(index uint8) string {
	return itemName(m.Cabs, index)
}

// CabIndex returns the effect_type index for a named cab model.
func (m Model) CabIndex(name string) (uint8, bool) {
	return itemIndex(m.Cabs, name)
}

// EffectName returns the human-readable effect name for a module and
// effect_type index. Modules whose models the catalog lists answer from that
// list - the GE100 Pro's noise gate has three models, say - while modules with a
// single fixed effect (the GE150 Pro Li's NS and EQ) answer with the module's
// own name.
func (m Model) EffectName(module string, index uint8) string {
	key := strings.ToLower(module)
	switch key {
	case "amp":
		return m.AmpName(index)
	case "cab":
		return m.CabName(index)
	}
	if name := itemName(m.Effects[key], index); name != "" {
		return name
	}
	switch key {
	case "ns":
		return "Noise Gate"
	case "eq":
		return "EQ"
	}
	return ""
}

// EffectIndex returns the effect_type index for a named effect in a module. It
// is the inverse of EffectName, including for the amp and cab modules, whose
// models live in their own lists.
func (m Model) EffectIndex(module, name string) (uint8, bool) {
	switch strings.ToLower(module) {
	case "amp":
		return m.AmpIndex(name)
	case "cab":
		return m.CabIndex(name)
	}
	return itemIndex(m.Effects[strings.ToLower(module)], name)
}

// InspiredAmp returns the real amplifier an amp model emulates.
func (m Model) InspiredAmp(name string) (string, bool) {
	return itemInspiredBy(m.Amps, name)
}

// InspiredCab returns the real cabinet a cab model emulates.
func (m Model) InspiredCab(name string) (string, bool) {
	return itemInspiredBy(m.Cabs, name)
}

// InspiredFX returns the real effect an effect (module, name) emulates.
func (m Model) InspiredFX(module, name string) (string, bool) {
	return itemInspiredBy(m.Effects[strings.ToLower(module)], name)
}

func itemName(items []Item, index uint8) string {
	if int(index) >= len(items) {
		return ""
	}
	return items[index].Name
}

func itemIndex(items []Item, name string) (uint8, bool) {
	for i, it := range items {
		if strings.EqualFold(it.Name, name) {
			return uint8(i), true
		}
	}
	return 0, false
}

func itemInspiredBy(items []Item, name string) (string, bool) {
	for _, it := range items {
		if strings.EqualFold(it.Name, name) {
			return it.InspiredBy, it.InspiredBy != ""
		}
	}
	return "", false
}

// FXSpec is one effect to place in a module of the fixed chain. Params holds
// the module's raw knob values keyed by canonical name (e.g. gain, rate,
// level, threshold, band1..band12, time_ms).
type FXSpec struct {
	Module  string // fx, od, mod, delay, reverb, ns or eq
	Type    string // effect name within that module
	Enabled bool
	Params  Params
}

// Spec is a tone to dial in on a Mooer device. AmpParams/CabParams carry the
// amp/cab knob values keyed by canonical name.
type Spec struct {
	Name      string
	Amp       string // amp model name, or a real-hardware description to resolve
	AmpParams Params
	Cab       string // cab model name or description (optional)
	CabParams Params
	FX        []FXSpec
}

// ResolveAmp finds the amp effect_type for a query: exact model name first,
// then a case-insensitive substring match against the "inspired by" hardware.
func (m Model) ResolveAmp(query string) (uint8, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return 0, fmt.Errorf("an amp is required")
	}
	if index, ok := m.AmpIndex(q); ok {
		return index, nil
	}
	for i, a := range m.Amps {
		if a.InspiredBy != "" && strings.Contains(strings.ToLower(a.InspiredBy), strings.ToLower(q)) {
			return uint8(i), nil
		}
	}
	return 0, fmt.Errorf("no %s amp matches %q; list them with mooer_catalog_list_amps", m.Name, q)
}

// ResolveCab finds the cab effect_type for a query. An empty query returns 0
// (cab is optional).
func (m Model) ResolveCab(query string) (uint8, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return 0, nil
	}
	if index, ok := m.CabIndex(q); ok {
		return index, nil
	}
	for i, c := range m.Cabs {
		if c.InspiredBy != "" && strings.Contains(strings.ToLower(c.InspiredBy), strings.ToLower(q)) {
			return uint8(i), nil
		}
	}
	return 0, fmt.Errorf("no %s cab matches %q; list them with mooer_catalog_list_cabs", m.Name, q)
}

// ResolveFX finds the effect_type for a named effect in a module.
func (m Model) ResolveFX(module, name string) (uint8, error) {
	if index, ok := m.EffectIndex(module, name); ok {
		return index, nil
	}
	return 0, fmt.Errorf("no %s %s effect %q", m.Name, module, name)
}

// specValidator is implemented by a device's codec when the device stores knobs
// its own way. BuildPreset then checks a Spec against the device's own knobs and
// ranges before applying a value, so a typo or an out-of-range value is reported
// instead of landing on the device as a clamped byte.
type specValidator interface {
	ValidateSpec(Model, Spec) error
}

// normalizeModule maps a Spec's module name onto the shared preset's module
// keys: the chain calls the overdrive module DS/OD, every other module is its
// own name.
func normalizeModule(name string) string {
	module := strings.ToLower(strings.TrimSpace(name))
	if module == "ds" {
		return "od"
	}
	return module
}

// BuildPreset resolves a Spec into a concrete Preset for this model.
func (m Model) BuildPreset(s Spec) (Preset, error) {
	p := New()
	p.Name = s.Name

	if v, ok := m.codec.(specValidator); ok {
		if err := v.ValidateSpec(m, s); err != nil {
			return p, err
		}
	}

	ampIndex, err := m.ResolveAmp(s.Amp)
	if err != nil {
		return p, err
	}
	SetModule(&p, "amp", ampIndex, true)
	applyAmpParams(&p.Amp, normalizeParams(s.AmpParams))

	if s.Cab != "" {
		cabIndex, err := m.ResolveCab(s.Cab)
		if err != nil {
			return p, err
		}
		SetModule(&p, "cab", cabIndex, true)
		applyCabParams(&p.Cab, normalizeParams(s.CabParams))
	}

	for _, f := range s.FX {
		module := normalizeModule(f.Module)
		index, err := m.ResolveFX(module, f.Type)
		if err != nil {
			return p, err
		}
		SetModule(&p, module, index, f.Enabled)
		applyModuleParams(&p, module, normalizeParams(f.Params))
	}
	return p, nil
}

// applyModuleParams writes raw knob values onto one module. Amp and cab are
// handled by BuildPreset directly (they sit on the Spec, not in FX).
func applyModuleParams(p *Preset, module string, params Params) {
	switch module {
	case "fx":
		applyFXParams(&p.FX, params)
	case "od":
		applyDriveParams(&p.Drive, params)
	case "ns":
		applyNoiseGateParams(&p.NoiseGate, params)
	case "eq":
		applyEQParams(&p.EQ, params)
	case "mod":
		applyModParams(&p.Mod, params)
	case "delay":
		applyDelayParams(&p.Delay, params)
	case "reverb":
		applyReverbParams(&p.Reverb, params)
	}
}
