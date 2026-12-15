package audio

import "math"

// An effect estimator runs out of material, not out of effects: a wall of notes
// leaves no note-off for a tail and no gap for a repeat to stand in. Saying
// nothing would read as "the player used nothing", so the profile names what it
// could not measure instead.
const (
	// denseShare is the share of the envelope above the repeat threshold at
	// which the notes run together and no repeat can be separated.
	denseShare = 0.6

	// tailOverQuietDB is how far a take's last moment must still sit above the
	// recording's own quiet before it counts as sound that is still going when
	// the recorder stops.
	tailOverQuietDB = 10
)

// unmeasuredEffects names the effect entries this recording did not support.
func unmeasuredEffects(s Signal, fx FX) []string {
	var unmeasured []string
	if !fx.DelayMS.Valid() && repeatDensity(s) > denseShare {
		unmeasured = append(unmeasured, "fx.delay_ms")
	}
	if fx.DelayMS.Valid() && !fx.FeedbackDB.Valid() {
		// The delay is known and the echo is not: a ripple gives the time and
		// never the repeats' level, and a train of two repeats has no pair to
		// measure a drop between.
		unmeasured = append(unmeasured, "fx.feedback_db", "fx.wet_mix_db")
	}
	if !fx.ReverbRT60S.Valid() && (!hasNoteOff(s) || aTailOutlivesTheTake(s)) {
		unmeasured = append(unmeasured, "fx.reverb_rt60_s")
	}
	return unmeasured
}

// aTailOutlivesTheTake reports whether the take stops while something is
// still sounding above the recording's own quiet. A hall longer than the
// recording leaves that: the decay fit has the note-off it needs but not the
// fifteen decibels it extrapolates from, so the room is not absent — it is
// still going when the recorder stops, and no length can be named.
func aTailOutlivesTheTake(s Signal) bool {
	levels := envelopeLevels(s, envelopeStepSeconds)
	if len(levels) == 0 {
		return false
	}
	quiet := levels[0]
	for _, level := range levels {
		if level < quiet {
			quiet = level
		}
	}
	end := levels[len(levels)-1]
	if quiet <= 0 {
		return end > 0
	}
	return 20*math.Log10(end/quiet) > tailOverQuietDB
}

// repeatDensity is the share of the envelope loud enough to count as one note
// run. A note with repeats drops below it between events; playing does not.
func repeatDensity(s Signal) float64 {
	levels := envelopeLevels(s, envelopeStepSeconds)
	if len(levels) == 0 {
		return 0
	}
	peak, _ := peakOf(levels)
	if peak <= 0 {
		return 0
	}
	threshold := minRepeatLevel * peak
	loud := 0
	for _, level := range levels {
		if level >= threshold {
			loud++
		}
	}
	return float64(loud) / float64(len(levels))
}

// hasNoteOff reports whether the recording has an abrupt note-off at all, which
// is the one thing a tail can be measured after.
func hasNoteOff(s Signal) bool {
	_, stops, ok := reverbNoteOffs(s)
	return ok && len(stops) > 0
}
