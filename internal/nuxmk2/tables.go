package nuxmk2

import "github.com/d-led/guitar-modeler-mcp/internal/nux"

// Catalog is this unit's model tables as a preset reader and writer sees them
// — the same questions the Mighty Plug Pro's Catalog answers, answered from
// the MKII lists.
type Catalog struct{}

// Mighty is the catalog of the Mighty Lite MKII and the Mighty 8BT MKII.
var Mighty = Catalog{}

// Payload says what this unit's preset carries beyond the block bytes: nothing.
// A MKII chain is fixed and the payload holds no chain order, no name and no
// tempo — it stops at the patch level.
func (Catalog) Payload() nux.Payload { return nux.Payload{} }

// HeadByKey returns the head with the given key ("amp", "cab", …).
func (Catalog) HeadByKey(key string) (nux.Head, bool) { return HeadByKey(key) }

// HeadAt returns the head whose byte offset in the payload is index.
func (Catalog) HeadAt(index int) (nux.Head, bool) { return HeadAt(index) }

// Effects returns every model on a head, in wire-index order.
func (Catalog) Effects(head string) []nux.Effect { return Effects(head) }

// EffectOn returns the model at a wire index on a head.
func (Catalog) EffectOn(head string, index int) (nux.Effect, bool) { return EffectOn(head, index) }

// EffectByName looks a model up across every head.
func (Catalog) EffectByName(name string) (nux.Effect, bool) { return EffectByName(name) }

// InspiredBy returns the real hardware a model emulates.
func (Catalog) InspiredBy(e nux.Effect) string { return InspiredBy(e) }

// IsBassAmp reports whether a model stands for a bass amplifier.
func (Catalog) IsBassAmp(name string) bool { return IsBassAmp(name) }
