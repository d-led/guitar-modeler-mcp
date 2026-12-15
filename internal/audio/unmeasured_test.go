package audio

import (
	"context"
	"math"
	"testing"
)

func TestAnEchoOutOfReachIsNamedUnmeasurable(t *testing.T) {
	// The envelope never separates into repeats, and the comb search stops at
	// half a frame, so a 600 ms echo under this playing cannot be read - and the
	// profile has to say that instead of reporting the part as dry.
	echoed := withEcho(realisticRiff(testRate), testRate, 0.6, 0.5)
	fx, err := fxFrom(context.Background(), signalAt(testRate, echoed), 0)
	if err != nil {
		t.Fatal(err)
	}

	if fx.DelayMS.Valid() {
		t.Fatalf("delay = %.0f ms, want unmeasured: the echo is longer than a frame resolves", fx.DelayMS.Value)
	}
	if !contains(fx.Unmeasured, "fx.delay_ms") {
		t.Fatalf("unmeasured = %v, want fx.delay_ms named for an echo out of reach", fx.Unmeasured)
	}
}

func TestALineWithNoNoteOffNamesTheReverbItCannotShow(t *testing.T) {
	fx, err := fxFrom(context.Background(), signalAt(testRate, sine(220, 3, testRate)), 0)
	if err != nil {
		t.Fatal(err)
	}

	if !contains(fx.Unmeasured, "fx.reverb_rt60_s") {
		t.Fatalf("unmeasured = %v, want fx.reverb_rt60_s named without a note-off to follow", fx.Unmeasured)
	}
}

func TestATailTheTakeEndsInNamesTheReverbItCannotFit(t *testing.T) {
	// A hall at its longest setting is still sounding when the recorder stops:
	// the note-off is there but the tail has not fallen the fifteen decibels a
	// decay fit extrapolates from, so no room time may be named — and the take
	// must not read as dry either.
	fx, err := fxFrom(context.Background(), signalAt(testRate, tailOutlivingTake(testRate, 8, 120)), 0)
	if err != nil {
		t.Fatal(err)
	}

	if fx.ReverbRT60S.Valid() {
		t.Fatalf("RT60 = %+v, want unmeasured: eight seconds cannot span a 120 s decay", fx.ReverbRT60S)
	}
	if !contains(fx.Unmeasured, "fx.reverb_rt60_s") {
		t.Fatalf("unmeasured = %v, want fx.reverb_rt60_s named for a tail the take ended in", fx.Unmeasured)
	}
}

func TestADryNoteAfterItsStopIsNotBlamedForAReverb(t *testing.T) {
	fx, err := fxFrom(context.Background(), signalAt(testRate, dryNoteThenFloor(testRate)), 0)
	if err != nil {
		t.Fatal(err)
	}

	if contains(fx.Unmeasured, "fx.reverb_rt60_s") {
		t.Fatalf("unmeasured = %v, want no reverb named: the take stops dead onto its own floor", fx.Unmeasured)
	}
}

// tailOutlivingTake is what the THR-II USB take of a hall at its longest
// setting looks like: half a second of the recorder's own floor, a note that
// stops dead, and a room so long the take ends before the tail has fallen
// fifteen decibels.
func tailOutlivingTake(sampleRate int, seconds, rt60 float64) []float64 {
	samples := make([]float64, int(seconds*float64(sampleRate)))
	const leadSeconds, noteSeconds, floorLevel = 0.5, 0.3, 1e-4
	tau := rt60 / 6.907755
	for i := range samples {
		t := float64(i) / float64(sampleRate)
		level := floorLevel
		if t >= leadSeconds && t < leadSeconds+noteSeconds {
			level = 1.0
		} else if t >= leadSeconds+noteSeconds {
			level = 0.25*math.Exp(-(t-leadSeconds-noteSeconds)/tau) + floorLevel
		}
		samples[i] = level * math.Sin(2*math.Pi*440*t)
	}
	normalize(samples, 0.8)
	return samples
}

// dryNoteThenFloor is a one-second note that stops dead onto the recording's
// own floor, which then runs on for three seconds.
func dryNoteThenFloor(sampleRate int) []float64 {
	samples := make([]float64, 4*sampleRate)
	for i := range samples {
		t := float64(i) / float64(sampleRate)
		level := 1e-4
		if t < 1.0 {
			level = 1.0
		}
		samples[i] = level * math.Sin(2*math.Pi*440*t)
	}
	normalize(samples, 0.8)
	return samples
}

func TestANoteWithRepeatsIsMeasuredRatherThanBlamed(t *testing.T) {
	fx, err := fxFrom(context.Background(), signalAt(testRate, noteWithRepeats(testRate)), 0)
	if err != nil {
		t.Fatal(err)
	}

	if !fx.DelayMS.Valid() {
		t.Fatalf("delay = %+v, want the 300 ms echo measured", fx.DelayMS)
	}
	if math.Abs(fx.DelayMS.Value-300) > 20 {
		t.Fatalf("delay = %.0f ms, want 300 ms", fx.DelayMS.Value)
	}
	if len(fx.Unmeasured) != 0 {
		t.Fatalf("unmeasured = %v, want nothing named when the material shows the echo", fx.Unmeasured)
	}
}

// noteWithRepeats is one note and two quieter copies of it, 300 ms apart.
func noteWithRepeats(sampleRate int) []float64 {
	samples := make([]float64, sampleRate*3/2)
	for repeat, level := range []float64{1, 0.5, 0.25} {
		start := int(float64(repeat) * 0.3 * float64(sampleRate))
		for k := 0; start+k < len(samples) && k < int(0.12*float64(sampleRate)); k++ {
			sec := float64(start+k) / float64(sampleRate)
			samples[start+k] += level * math.Sin(2*math.Pi*220*sec)
		}
	}
	normalize(samples, 0.8)
	return samples
}
