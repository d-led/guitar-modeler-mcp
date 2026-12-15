package audio

import (
	"context"
	"math"
	"testing"
)

// TestTheQuietFloorIsNotVoicedAsAPitchOfTheTake pins the defect a THR-II take
// showed: 1.1 s of recorder floor before the note, 1.5 s of note, 3.4 s of floor
// after it, and the floor was voiced on 87% of the frames - the take read 50 Hz
// on a 247 Hz note, and the instrument class followed the floor into "bass".
func TestTheQuietFloorIsNotVoicedAsAPitchOfTheTake(t *testing.T) {
	samples := make([]float64, 2*testRate)
	noteStart := 3 * testRate / 4
	note := sine(220, 0.5, testRate)
	for i := range samples {
		samples[i] = 0.0005 * math.Sin(2*math.Pi*50*float64(i)/float64(testRate))
	}
	for i, v := range note {
		samples[noteStart+i] += 0.3 * v
	}

	track, err := TrackF0(context.Background(), Signal{SampleRate: testRate, Samples: samples}, DefaultPitchConfig)
	if err != nil {
		t.Fatalf("track: %v", err)
	}

	if relative := math.Abs(track.MedianHz-220) / 220; relative > 0.02 {
		t.Fatalf("median f0 = %.1f Hz, want the note's 220 Hz: the quiet floor was voiced", track.MedianHz)
	}
	if track.MinHz < 200 {
		t.Fatalf("lowest voiced frame = %.1f Hz, want the note only", track.MinHz)
	}
}

// TestANoteThatDecaysIsStillVoiced guards the other side of the gate: a note
// whose last frame is thirty decibels below its first is still the note.
func TestANoteThatDecaysIsStillVoiced(t *testing.T) {
	decay := Signal{SampleRate: testRate, Samples: decayingSignal(testRate, 0.3)}
	track, err := TrackF0(context.Background(), decay, DefaultPitchConfig)
	if err != nil {
		t.Fatalf("track: %v", err)
	}

	if track.Voiced == 0 {
		t.Fatal("a decaying note must stay voiced to its end")
	}
	last := track.frames[len(track.frames)-1].Start
	if last < int(0.8*float64(testRate)) {
		t.Fatalf("last voiced frame at %.2f s, want the decaying tail voiced past 0.8 s",
			float64(last)/float64(testRate))
	}
}
