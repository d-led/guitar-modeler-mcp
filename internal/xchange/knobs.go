package xchange

import (
	"math"
	"sort"
)

// Knob is one carried value with the unit it is measured in, so a rounded
// number can only land on a knob measured the same way.
type Knob struct {
	Value float64
	Unit  Unit
}

// Knobs are one block's carried values, keyed by canonical knob name.
type Knobs map[string]Knob

// Carry reads the block's values for the given canonical knobs. A unitless
// value travels as its dial position on a percent scale, and a unit no encoder
// can take is left out rather than guessed.
func Carry(block Block, carried []string) Knobs {
	out := make(Knobs, len(carried))
	for _, canonical := range carried {
		p, ok := paramByCanonical(block, canonical)
		if !ok {
			continue
		}
		switch p.Unit {
		case UnitRaw:
			if position, ok := p.Position(); ok {
				out[canonical] = Knob{Value: position * 100, Unit: UnitPercent}
			}
		case UnitPercent, UnitMillisecond, UnitSecond:
			out[canonical] = Knob{Value: p.Value, Unit: p.Unit}
		}
	}
	return out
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
