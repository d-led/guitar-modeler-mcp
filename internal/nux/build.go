package nux

import (
	"fmt"
	"strings"
)

// Block is one block of a preset to build: the model it runs, whether it
// plays, and the knob values it is given by the knob's own label.
type Block struct {
	Model  string
	Off    bool
	Params map[string]float64
}

// Spec is a preset to build: its name, its tempo, its patch level and the
// models its heads run. A level left at UnsetLevel is the 0 dB position.
type Spec struct {
	Name   string
	Tempo  uint16
	Level  int
	Blocks []Block
}

// UnsetLevel tells a spec that no patch level was given.
const UnsetLevel = -1

// Build writes a preset from a spec through a unit's own catalog: every block
// starts at its model's default knobs, the named knobs override them, and the
// chain keeps the factory order. A head holds one block, so a second block on
// the same head is refused rather than overwriting the first.
func Build(t UnitCatalog, s Spec) (Preset, error) {
	p := New()
	p.Name = s.Name
	p.Tempo = s.Tempo
	p.SetByte(MasterSlot, levelByte(s.Level))

	used := make(map[int]string, len(s.Blocks))
	for _, b := range s.Blocks {
		if err := placeBlock(t, &p, b, used); err != nil {
			return Preset{}, err
		}
	}
	return p, nil
}

// levelByte is the stored patch level a spec asks for.
func levelByte(level int) byte {
	if level < 0 || level > 100 {
		return LevelUnity
	}
	return byte(level) // #nosec G115 -- clamped to the payload's 0..100 range
}

// placeBlock sets one block on its head.
func placeBlock(t UnitCatalog, p *Preset, b Block, used map[int]string) error {
	e, ok := t.EffectByName(b.Model)
	if !ok {
		return fmt.Errorf("no model %q on this unit", b.Model)
	}
	h, ok := t.HeadByKey(e.Head)
	if !ok {
		return fmt.Errorf("model %q sits on no head", b.Model)
	}
	if other, taken := used[h.Index]; taken {
		return fmt.Errorf("the %s head already holds %s, so it cannot also hold %s", h.Group, other, e.Name)
	}
	used[h.Index] = e.Name
	p.Heads[h.Index] = HeadState{Model: e.Index, On: !b.Off}
	for _, def := range e.Params {
		p.SetByte(def.Slot, def.Byte(def.Default))
	}
	return setKnobs(p, e, b.Params)
}

// setKnobs writes the named knob values onto a model, refusing a name the
// model has no knob for rather than silently dropping the setting.
func setKnobs(p *Preset, e Effect, params map[string]float64) error {
	for name, value := range params {
		def, ok := knobOn(e, name)
		if !ok {
			return fmt.Errorf("%s has no knob %q; its knobs are %s", e.Name, name, knobNames(e))
		}
		p.SetByte(def.Slot, def.Byte(value))
	}
	return nil
}

// knobOn finds a knob of a model by its label, ignoring case and spacing.
func knobOn(e Effect, name string) (ParamDef, bool) {
	for _, def := range e.Params {
		if strings.EqualFold(strings.ReplaceAll(def.Name, " ", ""), strings.ReplaceAll(name, " ", "")) {
			return def, true
		}
	}
	return ParamDef{}, false
}

// knobNames lists a model's knobs for a message.
func knobNames(e Effect) string {
	names := make([]string, 0, len(e.Params))
	for _, def := range e.Params {
		names = append(names, def.Name)
	}
	return strings.Join(names, ", ")
}
