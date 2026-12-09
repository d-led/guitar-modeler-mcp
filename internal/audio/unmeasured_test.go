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
