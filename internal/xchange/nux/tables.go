// Package nux converts between a Mighty-family preset payload and the neutral
// preset. The payload's bytes have one shape for the whole family — head bytes,
// parameter slot groups, the patch level — while the models those bytes name
// are each unit's own list, so a conversion asks a Tables for the unit it is
// reading or writing (the Plug Pro's device.Mighty, or the MKII pair's
// internal/nuxmk2).
package nux

import device "github.com/d-led/guitar-modeler-mcp/internal/nux"

// Tables is the model catalog a Mighty payload is read and written through.
type Tables interface {
	// HeadByKey is the head a block key names ("amp", "cab", …).
	HeadByKey(key string) (device.Head, bool)
	// HeadAt is the head a payload's head byte offset carries.
	HeadAt(index int) (device.Head, bool)
	// EffectOn is the model a head byte's wire index selects.
	EffectOn(head string, index int) (device.Effect, bool)
	// EffectByName is the model a block's model name selects.
	EffectByName(name string) (device.Effect, bool)
	// InspiredBy is the real hardware a model emulates.
	InspiredBy(e device.Effect) string
	// IsBassAmp reports whether a model stands for a bass amplifier.
	IsBassAmp(name string) bool
	// Payload says what the unit's preset carries beyond its block bytes.
	Payload() device.Payload
}
