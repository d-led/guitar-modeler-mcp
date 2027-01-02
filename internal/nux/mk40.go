package nux

import "strings"

// Catalog40 is the NUX Mighty 40 MKII's model tables. The unit writes the same
// 128-byte payload the Plug Pro does — the same head bytes, the same slot
// groups, the same patch level — and reads it through the same wire indices;
// what differs is which models it runs:
//
//   - amplifiers: the Plug Pro's 1..25, then three of its own at 26..28, where
//     the Plug Pro holds its bass and acoustic models;
//   - no cabinet models: the cabinet simulation is a switch on the unit, not a
//     model in the preset;
//   - modulation 1..11, delay and reverb without the entry the Plug Pro keeps
//     at the end of each list, so their later indices shift down by one.
//
// The tables are transcribed from the per-device catalogue NUX's own Mighty
// Editor (2.4.7.5) embeds for the unit; the wire indices are its own.
type Catalog40 struct{}

// Mighty40 is the catalog of the NUX Mighty 40 MKII.
var Mighty40 = Catalog40{}

// fortyAmps are the amplifiers the unit holds in place of the Plug Pro's bass
// and acoustic models. NUX names them and states nothing about the hardware
// they emulate, so they carry no attribution.
var fortyAmps = []Effect{
	{Head: HeadAmp, Index: 26, Name: "Vivo"},
	{Head: HeadAmp, Index: 27, Name: "Princeton"},
	{Head: HeadAmp, Index: 28, Name: "L Star"},
}

// slot is one model of the unit: the wire index its own head byte writes, and
// the Plug Pro row that holds the same model. Where the unit's list is the Plug
// Pro's first entries the two numbers agree; where the unit drops an entry
// (the delay and reverb lists) the ones after it move down.
type slot struct{ own, shared int }

func inOrder(head string, indices ...int) []slot {
	out := make([]slot, 0, len(indices))
	for i, index := range indices {
		out = append(out, slot{own: i + 1, shared: index})
	}
	return out
}

// fortyModels is every head of the unit, as the pairs its head byte and the
// Plug Pro's tables relate by.
var fortyModels = map[string][]slot{
	HeadAmp:    inOrder(HeadAmp, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25),
	HeadComp:   inOrder(HeadComp, 1, 2, 3),
	HeadEFX:    inOrder(HeadEFX, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14),
	HeadMod:    inOrder(HeadMod, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11),
	HeadDelay:  inOrder(HeadDelay, 1, 2, 3, 4, 6),  // the Plug Pro's Pan Delay (5) is not on this unit
	HeadReverb: inOrder(HeadReverb, 1, 2, 3, 4, 6), // nor its Shimmer (5)
	// the equaliser keeps the Plug Pro's numbering: the unit's two bands are its
	// 6-Band at 1 and 10-Band at 3
	HeadEQ: {slot{own: 1, shared: 1}, slot{own: 3, shared: 3}},
	// the gate is the single model the payload holds at 1
	HeadGate: inOrder(HeadGate, 1),
}

// Effects returns the models the unit runs on a head, under the unit's own
// wire indices. A head the unit has no models on (the cabinet and the wah stub)
// answers empty.
func (Catalog40) Effects(head string) []Effect {
	slots := fortyModels[head]
	out := make([]Effect, 0, len(slots)+len(fortyAmps))
	for _, s := range slots {
		e, ok := EffectOn(head, s.shared)
		if !ok {
			continue
		}
		e.Index = s.own
		out = append(out, e)
	}
	if strings.EqualFold(head, HeadAmp) {
		out = append(out, fortyAmps...)
	}
	return out
}

// HeadByKey returns the head with the given key ("amp", "cab", …).
func (Catalog40) HeadByKey(key string) (Head, bool) { return HeadByKey(key) }

// HeadAt returns the head whose byte offset in the payload is index.
func (Catalog40) HeadAt(index int) (Head, bool) { return HeadAt(index) }

// EffectOn returns the model the unit's head byte selects.
func (c Catalog40) EffectOn(head string, index int) (Effect, bool) {
	for _, e := range c.Effects(head) {
		if e.Index == index {
			return e, true
		}
	}
	return Effect{}, false
}

// EffectByName looks a model up across every head the unit runs.
func (c Catalog40) EffectByName(name string) (Effect, bool) {
	q := strings.TrimSpace(name)
	for _, h := range heads {
		for _, e := range c.Effects(h.Key) {
			if strings.EqualFold(e.Name, q) {
				return e, true
			}
		}
	}
	return Effect{}, false
}

// InspiredBy returns the real hardware a model emulates, as the Mighty catalog
// names it: the unit's own three amplifiers are named and nothing more.
func (Catalog40) InspiredBy(e Effect) string { return InspiredBy(e) }

// IsBassAmp reports whether a model stands for a bass amplifier.
func (Catalog40) IsBassAmp(name string) bool { return IsBassAmp(name) }

// Payload says what the unit's preset carries beyond the block bytes: the same
// chain order, name and tempo the Plug Pro's payload does.
func (Catalog40) Payload() Payload { return Payload{Chain: true, Name: true, Tempo: true} }
