package audio

import (
	"context"
	"math"
	"testing"
)

// TestARoomIsReadWhileThePlayingContinues: a performance that never stops has no
// tail to fit, so the room is read from the level between the notes against the
// note spacing. The synthetic tail here falls 20 dB in 300 ms, i.e. RT60 0.9 s.
func TestARoomIsReadWhileThePlayingContinues(t *testing.T) {
	const rate = 44100
	roomed := signalAt(rate, withTail(noteLine(rate, 0.02), rate))

	rt60, notes := EstimateReverbFromBed(roomed)
	if !rt60.Valid() {
		t.Fatalf("a take with a 0.9 s tail must yield a room time, got %+v from %d notes", rt60, notes)
	}
	if math.Abs(rt60.Value-0.9) > 0.3 {
		t.Fatalf("room time = %.2f s, want 0.9 s ± 0.3", rt60.Value)
	}
}

// TestNoRoomWithoutARoomInTheGaps: a dry line falls to its own floor between the
// notes, which says nothing about a room.
func TestNoRoomWithoutARoomInTheGaps(t *testing.T) {
	const rate = 44100
	dry := signalAt(rate, noteLine(rate, 0.02))

	rt60, _ := EstimateReverbFromBed(dry)
	if rt60.Valid() {
		t.Fatalf("a dry line reported a room of %.2f s", rt60.Value)
	}
}

// TestAProfileSaysWhichRouteMeasuredTheRoom: the room time carries the name of
// the measurement behind it, because a fitted tail and a gap bed are different
// claims.
func TestAProfileSaysWhichRouteMeasuredTheRoom(t *testing.T) {
	const rate = 44100
	profile, err := Analyze(context.Background(), signalAt(rate, withTail(noteLine(rate, 0.02), rate)),
		Provenance{Input: InputAmp}, DefaultConfig)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if !profile.FX.ReverbRT60S.Valid() {
		t.Fatalf("reverb = %+v, want a room time", profile.FX.ReverbRT60S)
	}
	if profile.FX.ReverbMethod == "" {
		t.Fatal("a measured room time must say which route measured it")
	}
}
