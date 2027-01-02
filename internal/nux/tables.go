package nux

// Payload says what a Mighty preset carries beyond its block bytes. The Plug
// Pro and the Space carry the chain order, the preset name and the tempo; a
// MKII unit's payload stops at the patch level.
type Payload struct {
	Chain bool
	Name  bool
	Tempo bool
}

// Catalog is this unit's model tables as a preset reader and writer sees them:
// which head a model sits on, which model a head byte names, what the model
// stands for, and what the preset payload carries beyond its block bytes. The
// Plug Pro and the Space read and write their presets through Mighty; the MKII
// pair answers the same questions from its own list (internal/nuxmk2), so one
// conversion serves both layouts.
type Catalog struct{}

// Mighty is the catalog of the Mighty Plug Pro and the Mighty Space.
var Mighty = Catalog{}

// Payload says what this unit's preset carries beyond the block bytes.
func (Catalog) Payload() Payload {
	return Payload{Chain: true, Name: true, Tempo: true}
}

// HeadByKey returns the head with the given key ("amp", "cab", …).
func (Catalog) HeadByKey(key string) (Head, bool) { return HeadByKey(key) }

// HeadAt returns the head whose byte offset in the payload is index.
func (Catalog) HeadAt(index int) (Head, bool) { return HeadAt(index) }

// Effects returns every model on a head, in wire-index order.
func (Catalog) Effects(head string) []Effect { return Effects(head) }

// EffectOn returns the model at a wire index on a head.
func (Catalog) EffectOn(head string, index int) (Effect, bool) { return EffectOn(head, index) }

// EffectByName looks a model up across every head.
func (Catalog) EffectByName(name string) (Effect, bool) { return EffectByName(name) }

// InspiredBy returns the real hardware a model emulates.
func (Catalog) InspiredBy(e Effect) string { return InspiredBy(e) }

// IsBassAmp reports whether a model stands for a bass amplifier.
func (Catalog) IsBassAmp(name string) bool { return IsBassAmp(name) }
