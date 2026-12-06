package audio

import (
	"math"
	"strings"
)

// levelPrefix marks the entries that measure an absolute level instead of a
// shape. A gain change moves exactly these, so a comparison reports them as
// one level difference rather than as a different take.
const levelPrefix = "loudness."

// Comparison is a null test between two profiles of the same take: whether
// every gain-invariant measurement still agrees, which ones moved, and how far
// the level moved. It answers "is this the same take with only the gain moved"
// for a reamp or a bounce, and nothing about whether either take sounds good.
type Comparison struct {
	Same      bool         `json:"same"`
	Compared  int          `json:"compared"`            // shape entries measured on both sides
	Differing []FieldDelta `json:"differing,omitempty"` // entries that moved beyond their tolerance
	Unpaired  []string     `json:"unpaired,omitempty"`  // entries measured on one side only
	Level     LevelDelta   `json:"level"`
}

// FieldDelta is one shape entry that the two recordings disagree on.
type FieldDelta struct {
	Name  string  `json:"name"`
	A     float64 `json:"a"`
	B     float64 `json:"b"`
	Delta float64 `json:"delta"`
}

// LevelDelta is how far B sits above A on each level, in LU and dB. A field is
// measured only when both sides carry it.
type LevelDelta struct {
	IntegratedLUFS   Measurement `json:"integrated_lufs"`
	TruePeakDBTP     Measurement `json:"true_peak_dbtp"`
	ShortTermMaxLUFS Measurement `json:"short_term_max_lufs"`
	RangeLU          Measurement `json:"range_lu"`
}

// Compare null-tests two profiles. Same holds only when at least one shape
// entry was measured on both sides, all of them agree within their tolerance,
// and none is measured on one side alone: a field the second recording cannot
// show has not been proven unchanged. Entries unmeasured on both sides are out
// of scope for the pair and are not counted either way. The verdict errs
// towards "not proven the same": any entry past its tolerance is reported
// rather than averaged away.
func Compare(a, b Profile) Comparison {
	comparison := Comparison{Level: levelDelta(a.Loudness, b.Loudness)}
	for _, f := range features {
		if strings.HasPrefix(f.name, levelPrefix) {
			continue
		}
		comparison.pair(f, a, b)
	}
	comparison.Same = comparison.Compared > 0 && len(comparison.Differing) == 0 && len(comparison.Unpaired) == 0
	return comparison
}

// pair records one feature's verdict.
func (c *Comparison) pair(f feature, a, b Profile) {
	measuredA, measuredB := f.get(a), f.get(b)
	switch {
	case !measuredA.Valid() && !measuredB.Valid():
		return
	case !measuredA.Valid() || !measuredB.Valid():
		c.Unpaired = append(c.Unpaired, f.name)
		return
	}
	c.Compared++
	delta := measuredB.Value - measuredA.Value
	if math.Abs(delta) > f.tolerance {
		c.Differing = append(c.Differing, FieldDelta{Name: f.name, A: measuredA.Value, B: measuredB.Value, Delta: delta})
	}
}

// levelDelta is B minus A on every level.
func levelDelta(a, b Loudness) LevelDelta {
	return LevelDelta{
		IntegratedLUFS:   difference(a.IntegratedLUFS, b.IntegratedLUFS),
		TruePeakDBTP:     difference(a.TruePeakDBTP, b.TruePeakDBTP),
		ShortTermMaxLUFS: difference(a.ShortTermMaxLUFS, b.ShortTermMaxLUFS),
		RangeLU:          difference(a.RangeLU, b.RangeLU),
	}
}

// difference is b - a, unmeasured unless both sides carry it.
func difference(a, b Measurement) Measurement {
	if !a.Valid() || !b.Valid() {
		return Measurement{}
	}
	return Measured(b.Value-a.Value, 1)
}
