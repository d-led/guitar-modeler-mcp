package nux

import (
	"fmt"
	"math"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	device "github.com/d-led/guitar-modeler-mcp/internal/nux"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/plan"
)

// Encoded is a NUX preset built from a neutral preset and its plan, plus what
// the device could not take.
type Encoded struct {
	Preset   device.Preset
	Lost     []string // blocks that had no head, or no free one, on the NUX
	Verbatim []string // knobs copied at their value because the units matched

	// sharedLists says the source and the target count the same catalogues, so a
	// selector index means the same entry on both.
	sharedLists bool
	// tables is the unit's catalog, which every model lookup goes through.
	tables Tables
	// placed is the order the planned blocks landed in, as head byte offsets.
	placed []int
}

// Encode builds a NUX preset for one Mighty unit from a neutral preset and
// the plan made for it. A knob value travels only when both devices measure it
// the same way (percent to percent, ms to a tempo knob, Hz to Hz, option index
// to an option index); otherwise the target block keeps its own default and
// the value is named as not carried.
func Encode(m device.Model, p xchange.Preset, report plan.Report) (Encoded, error) {
	return EncodeWith(device.Mighty, m.Name, p, report)
}

// EncodeWith builds the preset of the unit the given catalog describes. What
// the payload carries beyond the block bytes is the unit's own: the Plug Pro
// takes the preset's name, tempo and chain order, and a unit whose payload
// carries none of them (the MKII pair) keeps them out of the payload.
func EncodeWith(t Tables, target string, p xchange.Preset, report plan.Report) (Encoded, error) {
	if !strings.EqualFold(report.Target, target) {
		return Encoded{}, fmt.Errorf("the plan targets %q, this encoder writes %q", report.Target, target)
	}
	blocks := plan.BlocksByModel(p)
	encoded := Encoded{Preset: device.New(), sharedLists: report.SharedLists, tables: t}
	layout := t.Payload()
	if layout.Name {
		encoded.Preset.Name = p.Name
	}
	if layout.Tempo {
		encoded.Preset.Tempo = tempoOf(p.TempoBPM)
	}
	taken := map[string]bool{}

	encoded.Lost = append(encoded.Lost, plan.Apply(report, blocks, func(entry plan.Entry, block xchange.Block) error {
		return encoded.place(entry, block, taken)
	})...)

	// the patch level the neutral preset does not carry: written at the position
	// the byte is 0 dB at, rather than the payload's silent zero
	encoded.Preset.SetByte(device.MasterSlot, device.LevelUnity)
	if !taken[device.HeadAmp] {
		return Encoded{}, fmt.Errorf("no amp block could be placed on %s", target)
	}
	if layout.Chain {
		encoded.finishChain()
	} else {
		// A unit with a fixed chain carries no chain order: a blank shared
		// preset starts with the Plug Pro's, so it is dropped rather than
		// written into bytes this payload does not use.
		encoded.Preset.Chain = nil
	}
	return encoded, nil
}

// place puts one planned block into the head that carries its model. The
// device has one block per head, so a second block for a taken head is refused
// rather than overwriting the first.
func (e *Encoded) place(entry plan.Entry, block xchange.Block, taken map[string]bool) error {
	effect, ok := e.tables.EffectByName(entry.Target)
	if !ok {
		return fmt.Errorf("%q is not a NUX model", entry.Target)
	}
	if err := headAdmits(effect, xchange.Role(entry.Role)); err != nil {
		return err
	}
	head, _ := e.tables.HeadByKey(effect.Head)
	if taken[effect.Head] {
		return fmt.Errorf("the %s block is taken", effect.Head)
	}
	taken[effect.Head] = true

	e.Preset.Heads[head.Index] = device.HeadState{Model: effect.Index, On: true}
	e.placed = append(e.placed, head.Index)
	e.setDefaults(effect)
	e.carryKnobs(effect, block, entry.Carried)
	return nil
}

// setDefaults writes the model's own knob defaults, so a block the source could
// not carry a knob to still plays as the unit would set it — a tone knob at the
// payload's zero is a closed knob, not a default. The carried knobs are written
// over them afterwards.
func (e *Encoded) setDefaults(effect device.Effect) {
	for _, def := range effect.Params {
		e.Preset.SetByte(def.Slot, def.Byte(def.Default))
	}
}

// carryKnobs writes every carried knob the target block's own knob can take,
// and names the ones it cannot: a knob that exists but measures the value in
// another unit says so through whyLeft, a knob that does not exist keeps the
// plain sentence.
func (e *Encoded) carryKnobs(effect device.Effect, block xchange.Block, carried []string) {
	knobs, lost := xchange.CarryForWith(block, carried, e.sharedLists, e.whyLeft(effect))
	e.Lost = append(e.Lost, lost...)

	used := make([]string, 0, len(knobs))
	for canonical, knob := range knobs {
		def, ok := paramDefByCanonical(effect, canonical)
		if !ok {
			continue
		}
		value, ok := knobValue(def, knob)
		if !ok {
			continue
		}
		e.Preset.SetByte(def.Slot, def.Byte(value))
		used = append(used, canonical)
	}
	e.Lost = append(e.Lost, xchange.UnplacedValuesBecause(block.Model, knobs, used, e.whyLeft(effect))...)
	e.Verbatim = append(e.Verbatim, knobs.Names(block)...)
}

// whyLeft answers why the target block left a carried value behind, looking the
// knob up on the target model: the source's model name is not in this device's
// table, so it cannot say a knob exists.
func (e *Encoded) whyLeft(effect device.Effect) func(canonical string, value xchange.Knob) (string, bool) {
	return func(canonical string, value xchange.Knob) (string, bool) {
		return whyNot(effect, canonical, value)
	}
}

// whyNot says why the block left a value behind: its knob measures the same
// thing in another unit. It answers false when the block has no such knob.
func whyNot(effect device.Effect, canonical string, value xchange.Knob) (string, bool) {
	def, ok := paramDefByCanonical(effect, canonical)
	if !ok {
		return "", false
	}
	unit, ok := defUnit(def)
	if !ok || unit == value.Unit {
		return "", false
	}
	return xchange.WhyNotKnob(def.Name, unit, value.Unit), true
}

// knobValue is the value a target knob takes from a carried knob, in the
// knob's own formatter unit, or false when the two measure something else.
func knobValue(def device.ParamDef, knob xchange.Knob) (float64, bool) {
	switch def.Kind {
	case device.FormatPercent:
		return knob.Value, knob.Unit == xchange.UnitPercent
	case device.FormatDecibel:
		return knob.Value, knob.Unit == xchange.UnitDecibel
	case device.FormatTempo:
		return seconds(knob), knob.Unit == xchange.UnitMillisecond || knob.Unit == xchange.UnitSecond
	case device.FormatHertz, device.FormatHertzLog:
		return knob.Value, knob.Unit == xchange.UnitHertz
	case device.FormatSwitch:
		return knob.Value, knob.Unit == xchange.UnitIndex && int(knob.Value) >= 0 && int(knob.Value) < len(def.Options)
	}
	return 0, false
}

// seconds is a delay time in seconds, the unit a tempo table speaks.
func seconds(knob xchange.Knob) float64 {
	if knob.Unit == xchange.UnitSecond {
		return knob.Value
	}
	return knob.Value / 1000
}

// headAdmits reports whether a model may stand for a block of the given role:
// an amplifier model only on the amp head, a cabinet only on the cab head, and
// every other model as an effect.
func headAdmits(effect device.Effect, role xchange.Role) error {
	switch role {
	case xchange.RoleAmp, xchange.RoleBassAmp:
		if effect.Head != device.HeadAmp {
			return fmt.Errorf("%q is not an amplifier model", effect.Name)
		}
	case xchange.RoleCab:
		if effect.Head != device.HeadCab {
			return fmt.Errorf("%q is not a cabinet model", effect.Name)
		}
	case xchange.RoleFX:
		if effect.Head == device.HeadAmp || effect.Head == device.HeadCab {
			return fmt.Errorf("%q is not an effect model", effect.Name)
		}
	}
	return nil
}

// finishChain puts the heads the plan placed first, in the order the neutral
// preset played them, and fills the chain up with the untouched heads in the
// device's factory order.
func (e *Encoded) finishChain() {
	chain := append(make([]int, 0, 9), e.placed...)
	for _, head := range device.New().Chain {
		if !containsHead(chain, head) {
			chain = append(chain, head)
		}
	}
	e.Preset.Chain = chain
}

func containsHead(chain []int, head int) bool {
	for _, h := range chain {
		if h == head {
			return true
		}
	}
	return false
}

func tempoOf(bpm float64) uint16 {
	if bpm <= 0 {
		return 0
	}
	return uint16(math.Round(bpm))
}

// Carries reports whether a NUX model's own knob takes a value as it stands,
// which is the test the writer applies: a chooser asks before it picks a
// model, so a measured time lands on a delay that plays it.
func Carries(target string, param xchange.Param) bool {
	return CarriesWith(device.Mighty, target, param)
}

// CarriesWith asks the same question of the model in the given catalog.
func CarriesWith(t Tables, target string, param xchange.Param) bool {
	effect, ok := t.EffectByName(target)
	if !ok {
		return false
	}
	def, ok := paramDefByCanonical(effect, param.Canonical)
	if !ok {
		return false
	}
	unit, ok := defUnit(def)
	return ok && xchange.Takes(unit, param)
}

// defUnit is the unit a knob is measured in, so the shared carry rules can
// compare it with a value.
func defUnit(def device.ParamDef) (xchange.Unit, bool) {
	switch def.Kind {
	case device.FormatPercent:
		return xchange.UnitPercent, true
	case device.FormatDecibel:
		return xchange.UnitDecibel, true
	case device.FormatTempo:
		return xchange.UnitMillisecond, true
	case device.FormatHertz, device.FormatHertzLog:
		return xchange.UnitHertz, true
	case device.FormatSwitch:
		return xchange.UnitIndex, true
	}
	return "", false
}

// paramDefByCanonical is the model's knob for a canonical name.
func paramDefByCanonical(effect device.Effect, canonical string) (device.ParamDef, bool) {
	for _, def := range effect.Params {
		if cookbook.Canonical(def.Name) == canonical {
			return def, true
		}
	}
	return device.ParamDef{}, false
}
