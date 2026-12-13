package xchange

import (
	"fmt"
	"math"
	"sort"
	"strconv"
)

// Knob is one carried value with the unit it is measured in, so a rounded
// number can only land on a knob measured the same way.
type Knob struct {
	Value float64
	Unit  Unit
}

// Knobs are one block's carried values, keyed by canonical knob name.
type Knobs map[string]Knob

// PercentOfDecibel is a measured level as the fraction a per cent knob means: a
// repeat 6 dB down returns half the signal, so it sits at 50. The writers and a
// chooser share it, so the two cannot disagree about what a level means.
func PercentOfDecibel(db float64) float64 {
	return 100 * math.Pow(10, db/20)
}

// IsLevelKnob reports whether a canonical knob sets how much of the signal comes
// back, which is what a percentage and a decibel figure both describe.
func IsLevelKnob(canonical string) bool {
	switch canonical {
	case "feedback", "mix", "wet", "level":
		return true
	}
	return false
}

// Takes reports whether a knob that measures in unit takes the value as it
// stands: the knob's own unit, a dial position on a percentage knob, or a
// measured level made into the fraction a percentage means. Every writer applies
// this rule, so a chooser that asks it cannot pick a model whose knob the writer
// would leave at its own default.
func Takes(unit Unit, param Param) bool {
	if param.Unit == UnitRaw {
		_, ok := param.Position()
		return ok && unit == UnitPercent
	}
	if param.Unit == UnitDecibel && IsLevelKnob(param.Canonical) {
		return unit == UnitPercent
	}
	return unit == param.Unit
}

// Carry reads the block's values for the given canonical knobs. A unitless
// value travels as its dial position on a percent scale, and a unit no encoder
// can take is left out rather than guessed.
func Carry(block Block, carried []string) (Knobs, []string) {
	return CarryFor(block, carried, false)
}

// CarryFor is Carry with the two devices' catalogues described: sharedLists says
// they count the same lists, which is the case within one family, and then a
// selector travels as the entry it names. Across devices it is named for what it
// is - an entry in the source's own list - rather than as a knob the target has
// not got, because it has one and the number in it means another thing.
func CarryFor(block Block, carried []string, sharedLists bool) (Knobs, []string) {
	return CarryForWith(block, carried, sharedLists, nil)
}

// CarryForWith is CarryFor with the device's own answer for a value its block
// cannot take. A target whose knob measures the same thing in another unit can
// say so ("its Tone knob is a percentage, not hertz"); without the answer the
// report falls back to the flat "no knob there takes it", which is wrong when a
// knob does exist.
func CarryForWith(block Block, carried []string, sharedLists bool, why func(canonical string, value Knob) (string, bool)) (Knobs, []string) {
	out := make(Knobs, len(carried))
	var lost []string
	for _, canonical := range carried {
		p, ok := paramByCanonical(block, canonical)
		if !ok {
			continue
		}
		if knob, ok := placeable(p, sharedLists); ok {
			out[canonical] = knob
			continue
		}
		value := Knob{Value: p.Value, Unit: p.Unit}
		if reason, ok := whyOf(why, canonical, value); ok {
			lost = append(lost, UnplacedBecause(block.Model, canonical, value, reason))
			continue
		}
		lost = append(lost, whyLeft(block.Model, p, sharedLists))
	}
	return out, lost
}

// placeable is a value as the target's knob takes it, false when it cannot. A
// unitless value travels as its dial position on a percent scale, a level in
// decibels as the percentage it means - minus 6 dB per repeat is half the signal
// back - and an index only where both devices count the same list.
func placeable(p Param, sharedLists bool) (Knob, bool) {
	switch p.Unit {
	case UnitRaw:
		position, ok := p.Position()
		if !ok {
			return Knob{}, false
		}
		return Knob{Value: position * 100, Unit: UnitPercent}, true
	case UnitPercent, UnitMillisecond, UnitSecond:
		return Knob{Value: p.Value, Unit: p.Unit}, true
	case UnitDecibel:
		if !IsLevelKnob(p.Canonical) {
			return Knob{}, false
		}
		return Knob{Value: PercentOfDecibel(p.Value), Unit: UnitPercent}, true
	case UnitIndex:
		if !sharedLists {
			return Knob{}, false
		}
		return Knob{Value: p.Value, Unit: UnitIndex}, true
	}
	return Knob{}, false
}

// whyLeft is the sentence for a value that stayed behind. A level in decibels and
// a rate in hertz have no field on these devices, so they are named rather than
// dropped; a selector has a knob on the target, but the entry it names is the
// source's own, so the number is what does not travel.
func whyLeft(model string, p Param, sharedLists bool) string {
	if p.Unit == UnitIndex && !sharedLists {
		return UnplacedBecause(model, p.Canonical, Knob{Value: p.Value, Unit: p.Unit},
			"an index names an entry in the source device's own list")
	}
	return carryLoss(model, p)
}

// carryLoss says, in a sentence, that a value stayed behind.
func carryLoss(model string, p Param) string {
	return Unplaced(model, p.Canonical, Knob{Value: p.Value, Unit: p.Unit})
}

// ReadableValue writes a measured value the way a person reads it: whole numbers
// as they are, everything else to two decimals, so a report never prints
// 1.0270379156221006 where it means 1.03.
func ReadableValue(value float64) string {
	return strconv.FormatFloat(math.Round(value*100)/100, 'f', -1, 64)
}

// Unplaced is the sentence for a value the target has no knob for. A writer that
// consumes some of a block's carried values calls it for the rest, so a number
// is named whichever side of the conversion noticed it could not be placed.
func Unplaced(model, canonical string, knob Knob) string {
	return UnplacedBecause(model, canonical, knob, "no knob there takes it")
}

// UnplacedBecause is the same sentence with the reason the target gave, so a knob
// that exists but measures differently, or that does not reach far enough, says so
// instead of claiming there is no knob at all.
func UnplacedBecause(model, canonical string, knob Knob, because string) string {
	return fmt.Sprintf("%s: %s = %s %s stays where the device has it, because %s",
		model, canonical, ReadableValue(knob.Value), knob.Unit, because)
}

// UnplacedValues names every carried value that is not in used, in a stable
// order so a report never depends on map iteration. The model is the block's,
// so the sentences read like the ones Carry writes.
func UnplacedValues(model string, k Knobs, used []string) []string {
	return UnplacedValuesBecause(model, k, used, nil)
}

// UnplacedValuesBecause is UnplacedValues with the device's own reason: reason
// answers for a knob the target has but that measures the value in another unit,
// and answers false when the target has no such knob - a knob that exists is not
// the same news as one that does not.
func UnplacedValuesBecause(model string, k Knobs, used []string, reason func(canonical string, knob Knob) (string, bool)) []string {
	taken := make(map[string]bool, len(used))
	for _, name := range used {
		taken[name] = true
	}
	names := make([]string, 0, len(k))
	for name := range k {
		if !taken[name] {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	out := make([]string, 0, len(names))
	for _, name := range names {
		if because, ok := whyOf(reason, name, k[name]); ok {
			out = append(out, UnplacedBecause(model, name, k[name], because))
			continue
		}
		out = append(out, Unplaced(model, name, k[name]))
	}
	return out
}

// whyOf asks the device why it left a value behind, and says it did not answer
// when there is nothing to ask.
func whyOf(reason func(string, Knob) (string, bool), canonical string, knob Knob) (string, bool) {
	if reason == nil {
		return "", false
	}
	return reason(canonical, knob)
}

// WhyNotKnob is the sentence for a knob that exists but measures the value in
// another unit: "its Decay knob is a percentage, not seconds".
func WhyNotKnob(label string, knobUnit, valueUnit Unit) string {
	return fmt.Sprintf("its %s knob is %s, not %s", label, unitName(knobUnit), unitName(valueUnit))
}

// unitName says a unit the way a sentence needs it, so a reader is told a knob is
// a percentage rather than handed a symbol.
func unitName(unit Unit) string {
	switch unit {
	case UnitPercent:
		return "a percentage"
	case UnitDecibel:
		return "a level in decibels"
	case UnitHertz:
		return "a rate in hertz"
	case UnitSecond:
		return "seconds"
	case UnitMillisecond:
		return "milliseconds"
	case UnitIndex:
		return "a list of settings"
	case UnitPerceptual:
		return "a perceptual scale"
	case UnitRaw:
		return "a knob position"
	}
	return string(unit)
}

// Rounded reports the value measured in the given unit, rounded to a whole
// number.
func (k Knobs) Rounded(canonical string, unit Unit) (int, bool) {
	knob, ok := k[canonical]
	if !ok || knob.Unit != unit {
		return 0, false
	}
	return int(math.Round(knob.Value)), true
}

// Measure reports the value when it is measured in the given unit.
func (k Knobs) Measure(canonical string, unit Unit) (float64, bool) {
	knob, ok := k[canonical]
	if !ok || knob.Unit != unit {
		return 0, false
	}
	return knob.Value, true
}

// AmpOutput reads an amplifier's output level, which devices name differently:
// Master on the Gigboard and the THR, Volume (canonical "level") on the Waza
// Air. A value carried under either name answers both, and the unit check keeps
// a millisecond knob out of it.
func (k Knobs) AmpOutput() (int, bool) {
	for _, name := range []string{"master", "level"} {
		if value, ok := k.Rounded(name, UnitPercent); ok {
			return value, true
		}
	}
	return 0, false
}

// Names lists the carried knobs as "block.knob" for the verbatim report.
func (k Knobs) Names(block Block) []string {
	out := make([]string, 0, len(k))
	for canonical := range k {
		out = append(out, block.Model+"."+canonical)
	}
	sort.Strings(out)
	return out
}

func paramByCanonical(block Block, canonical string) (Param, bool) {
	for _, p := range block.Params {
		if p.Canonical == canonical {
			return p, true
		}
	}
	return Param{}, false
}
