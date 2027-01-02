package nuxmk2

import (
	"slices"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/device"
	"github.com/d-led/guitar-modeler-mcp/internal/nux"
)

// A MKII preset stores its parameters in the same byte slots the Mighty Plug
// Pro uses, so a knob, a head and a model are described the way internal/nux
// describes them.
type (
	// Effect is one model on a head: its wire index, name and parameters.
	Effect = nux.Effect
	// ParamDef is one editable parameter: byte slot, MIDI CC, formatter.
	ParamDef = nux.ParamDef
	// Head is one block of the chain: its name, byte offset and slot group.
	Head = nux.Head
	// HeadState is a head's model choice and bypass state.
	HeadState = nux.HeadState
	// FormatterKind classifies what a parameter's payload byte means.
	FormatterKind = nux.FormatterKind
)

// The formatter kinds a MKII parameter is written in.
const (
	FormatPercent  = nux.FormatPercent
	FormatDecibel  = nux.FormatDecibel
	FormatTempo    = nux.FormatTempo
	FormatHertz    = nux.FormatHertz
	FormatHertzLog = nux.FormatHertzLog
	FormatSwitch   = nux.FormatSwitch
)

// The heads a MKII preset places blocks on. A MKII chain is fixed, so these
// seven are the whole chain, in the order the unit runs them.
const (
	HeadAmp    = nux.HeadAmp
	HeadCab    = nux.HeadCab
	HeadDelay  = nux.HeadDelay
	HeadEFX    = nux.HeadEFX
	HeadGate   = nux.HeadGate
	HeadMod    = nux.HeadMod
	HeadReverb = nux.HeadReverb
)

// Heads returns the modeled block heads in chain order.
func Heads() []Head {
	return append([]Head(nil), heads...)
}

// HeadByKey returns the head with the given key ("amp", "cab", …).
func HeadByKey(key string) (Head, bool) {
	return device.Find(heads, func(h Head) bool { return strings.EqualFold(h.Key, key) })
}

// HeadAt returns the head whose byte offset in the payload is index.
func HeadAt(index int) (Head, bool) {
	return device.Find(heads, func(h Head) bool { return h.Index == index })
}

// Effects returns every model on a head, in wire-index order. The amplifier,
// cabinet and gate models are the shared Mighty ones.
func Effects(head string) []Effect {
	switch {
	case strings.EqualFold(head, nux.HeadAmp):
		return nux.Amps()
	case strings.EqualFold(head, nux.HeadCab):
		return nux.Cabs()
	case strings.EqualFold(head, nux.HeadGate):
		return nux.Effects(nux.HeadGate)
	}
	return device.Where(effects, func(e Effect) bool { return strings.EqualFold(e.Head, head) })
}

// Amps returns the amplifier models the unit offers. The unit runs the shared
// Mighty amplifier list but its picker leaves eight of them out; the wire
// indices stay the shared ones, so a preset that carries one of the eight still
// reads (see EffectOn).
func Amps() []Effect {
	return slices.DeleteFunc(append([]Effect(nil), nux.Amps()...),
		func(e Effect) bool { return !slices.Contains(ampIndices, e.Index) })
}

// Cabs returns the cabinet models.
func Cabs() []Effect { return Effects(HeadCab) }

// EffectByName looks a model up across every head: the unit's own effect
// lists first, then the shared Mighty amplifier, cabinet and gate models.
func EffectByName(name string) (Effect, bool) {
	q := strings.TrimSpace(name)
	if own, ok := device.Find(effects, func(e Effect) bool { return strings.EqualFold(e.Name, q) }); ok {
		return own, true
	}
	return nux.EffectByName(q)
}

// EffectOn returns the model at a wire index on a head. The amp head addresses
// the whole shared Mighty amplifier list: a preset carrying an amp the unit's
// picker leaves out still names its model, and reading is not the place to drop
// it.
func EffectOn(head string, index int) (Effect, bool) {
	set := Effects(head)
	if strings.EqualFold(head, HeadAmp) {
		set = nux.Amps()
	}
	return device.Find(set, func(e Effect) bool { return e.Index == index })
}

// IsBassAmp reports whether a model stands for a bass amplifier.
func IsBassAmp(name string) bool {
	return nux.IsBassAmp(name)
}

// mightyName is the name the shared Mighty catalog gives the same model: most
// MKII effects carry the name the Plug Pro uses, and two drop a word in the
// unit's own list.
var mightyName = map[string]string{
	"Digital": "Digital Delay",
	"PH 100":  "Phase 100",
}

// sharedModel is the shared Mighty catalog entry for the model, when the
// Plug Pro runs the same model.
func sharedModel(e Effect) (Effect, bool) {
	if other, ok := mightyName[e.Name]; ok {
		return nux.EffectByName(other)
	}
	return nux.EffectByName(e.Name)
}

// InspiredBy returns the real hardware a model emulates. The amplifier and
// cabinet rows answer from the shared Mighty catalog; an effect the Plug Pro
// also runs takes that unit's attribution, so both backends name the same gear
// the same way.
func InspiredBy(e Effect) string {
	shared, ok := sharedModel(e)
	if !ok {
		return ""
	}
	return nux.InspiredBy(shared)
}

// Aliases returns the other names the model's hardware goes by, as the shared
// Mighty catalog states them.
func Aliases(e Effect) []string {
	shared, ok := sharedModel(e)
	if !ok {
		return nil
	}
	return nux.Aliases(shared)
}
