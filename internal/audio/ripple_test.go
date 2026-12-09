package audio

import (
	"context"
	"math"
	"math/rand"
	"testing"
)

func TestTheRippleReadsAnEchoThroughAWallOfNotes(t *testing.T) {
	signal := signalAt(testRate, withEcho(realisticRiff(testRate), testRate, 0.12, 0.5))

	delay := EstimateDelayFromRipple(signal, 0)
	if !delay.Valid() {
		t.Fatal("delay unmeasured, want the 120 ms echo read from the ripple")
	}
	if math.Abs(delay.Value-120) > 5 {
		t.Fatalf("delay = %.1f ms, want 120 ms", delay.Value)
	}
	if event, _, _ := EstimateDelay(signal); event.Valid() {
		t.Fatalf("event-based delay = %+v, want none: the notes never separate, which is why the ripple exists",
			event)
	}
}

func TestTheRippleIgnoresThePlayingItIsUnder(t *testing.T) {
	delay := EstimateDelayFromRipple(signalAt(testRate, realisticRiff(testRate)), 0)
	if delay.Valid() {
		t.Fatalf("delay = %.1f ms, want unmeasured: notes struck at their own times are not a comb",
			delay.Value)
	}
}

func TestTheRippleReadsNoDelayFromARoom(t *testing.T) {
	delay := EstimateDelayFromRipple(signalAt(testRate, withTail(realisticRiff(testRate), testRate)), 0)
	if delay.Valid() {
		t.Fatalf("delay = %.1f ms, want unmeasured: a room spreads the sound, it does not repeat it",
			delay.Value)
	}
}

func TestTheRippleAgreesWithTheRepeatsWhenBothAreVisible(t *testing.T) {
	signal := signalAt(testRate, noteWithRepeats(testRate))

	ripple := EstimateDelayFromRipple(signal, 0)
	events, _, _ := EstimateDelay(signal)
	if !ripple.Valid() || !events.Valid() {
		t.Fatalf("ripple = %+v events = %+v, want both measured", ripple, events)
	}
	if difference := math.Abs(ripple.Value - events.Value); difference > 10 {
		t.Fatalf("ripple reads %.1f ms and the repeats read %.1f ms, want the same echo: the repeats "+
			"are timed from half-level crossings and the ripple from the comb, so a few ms apart is right",
			ripple.Value, events.Value)
	}
}

func TestAPeriodicFigureIsIndistinguishableFromAnEcho(t *testing.T) {
	// Not a defect to be fixed: a note repeated at exactly one interval is a
	// delayed copy of itself, so the comb is real and the number is honest about
	// the signal. Playing that never repeats a waveform identically stays below
	// the threshold, which is what the test above pins.
	delay := EstimateDelayFromRipple(signalAt(testRate, noteLine(testRate, 0.1)), 0)
	if !delay.Valid() {
		t.Fatal("delay unmeasured, want the 240 ms strike interval read as what it is")
	}
	if math.Abs(delay.Value-240) > 5 {
		t.Fatalf("delay = %.1f ms, want the 240 ms the notes repeat at", delay.Value)
	}
}

func TestAFxProfileFallsBackToTheRippleForItsDelay(t *testing.T) {
	withEchoSignal := signalAt(testRate, withEcho(realisticRiff(testRate), testRate, 0.12, 0.5))
	fx, err := fxFrom(context.Background(), withEchoSignal, 0)
	if err != nil {
		t.Fatal(err)
	}

	if !fx.DelayMS.Valid() {
		t.Fatal("delay unmeasured, want the profile to use the ripple")
	}
	if contains(fx.Unmeasured, "fx.delay_ms") {
		t.Fatalf("unmeasured = %v, must not name a delay it measured", fx.Unmeasured)
	}
	if !contains(fx.Unmeasured, "fx.feedback_db") {
		t.Fatalf("unmeasured = %v, want the feedback named: a ripple gives the time and not the repeats",
			fx.Unmeasured)
	}
}

// realisticRiff is twelve seconds of playing: notes of varied pitch, each
// decaying over its own length, struck at uneven intervals, over a little noise.
// It is what the ripple has to stay quiet on.
func realisticRiff(sampleRate int) []float64 {
	rng := rand.New(rand.NewSource(3))
	samples := make([]float64, sampleRate*12)
	pitches := []float64{98, 110, 123, 131, 147, 165, 196}
	for position := int(0.2 * float64(sampleRate)); position < len(samples)-sampleRate/2; {
		hz := pitches[rng.Intn(len(pitches))]
		length := int((0.35 + 0.35*rng.Float64()) * float64(sampleRate))
		decay := 3 + 5*rng.Float64()
		amplitude := 0.5 + 0.5*rng.Float64()
		for k := 0; k < length && position+k < len(samples); k++ {
			sec := float64(position+k) / float64(sampleRate)
			envelope := math.Exp(-decay * float64(k) / float64(length))
			samples[position+k] += amplitude * envelope * (math.Sin(2*math.Pi*hz*sec) +
				0.5*math.Sin(4*math.Pi*hz*sec) + 0.25*math.Sin(6*math.Pi*hz*sec))
		}
		position += int((0.18+0.10*rng.Float64())*float64(sampleRate)) + length/3
	}
	noise := rand.New(rand.NewSource(5))
	for i := range samples {
		samples[i] += 0.01 * noise.NormFloat64()
	}
	normalize(samples, 0.8)
	return samples
}

// withEcho adds a quieter copy of the whole signal, delaySeconds later.
func withEcho(samples []float64, sampleRate int, delaySeconds, level float64) []float64 {
	if delaySeconds <= 0 {
		return samples
	}
	offset := int(delaySeconds * float64(sampleRate))
	echoed := make([]float64, len(samples))
	for i := range samples {
		echoed[i] = samples[i]
		if i >= offset {
			echoed[i] += level * samples[i-offset]
		}
	}
	normalize(echoed, 0.8)
	return echoed
}

// withTail fills the gaps with a single-pole decay, the way a room does.
func withTail(samples []float64, sampleRate int) []float64 {
	decay := math.Pow(10, -1/(0.3*float64(sampleRate))) // -20 dB in 300 ms
	tailed := make([]float64, len(samples))
	previous := 0.0
	for i, sample := range samples {
		previous = sample + decay*previous
		tailed[i] = previous
	}
	normalize(tailed, 0.8)
	return tailed
}
