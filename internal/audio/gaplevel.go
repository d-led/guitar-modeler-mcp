package audio

import (
	"math"
	"sort"
)

// A dense recording hides the effects that the event-based estimators read: no
// note-off is left exposed for a tail, and the notes run into one another so no
// repeat separates out. What it does show is how much level is left between the
// notes. A dry performance drops its gaps, a room or a delay fills them.
const (
	// gapLevelNotePercentile and gapLevelGapPercentile pick the two levels the
	// gap level is measured between: the loud part of the envelope and its quiet
	// part, so the recording's own headroom does not enter the number.
	gapLevelNotePercentile = 0.95
	gapLevelGapPercentile  = 0.05
	// minGapLevelContrastDB is how far the gaps must sit below the notes before
	// there is a gap at all. A legato performance and a fully wet take have the
	// same flat-ish envelope, and neither says anything about the room.
	minGapLevelContrastDB = 3
	// gapLevelEnvelopeSeconds is the analysis envelope: 20 ms is longer than a
	// note's own period, so the pitch of the guitar cannot ripple the level that
	// the gaps are read from.
	gapLevelEnvelopeSeconds = 0.02
)

// EstimateGapLevel measures how far the level between notes sits below the
// notes. It is negative: about -15 dB for a dry performance, a few dB for a room
// or a delay. It reports empty when the envelope never leaves its own notes,
// because then the quiet part is not a gap and the number would be fiction.
//
// The measurement cannot tell a room from a legato line: both fill the gaps. It
// is reported with the reasons spelled out so a caller does not read it as a
// reverb time.
func EstimateGapLevel(s Signal) Measurement {
	levels := envelopeLevels(s, gapLevelEnvelopeSeconds)
	if len(levels) == 0 {
		return Measurement{}
	}
	sorted := append([]float64(nil), levels...)
	sort.Float64s(sorted)
	notes := percentileSorted(sorted, gapLevelNotePercentile)
	gaps := percentileSorted(sorted, gapLevelGapPercentile)
	if notes <= 0 {
		return Measurement{}
	}
	// Digital silence is the driest a gap can get; clamp it so the reading stays
	// a finite number instead of a logarithm of zero.
	contrast := 20 * math.Log10(math.Max(gaps, notes*1e-3)/notes)
	if contrast > -minGapLevelContrastDB {
		return Measurement{}
	}
	return Measured(contrast, 1)
}
