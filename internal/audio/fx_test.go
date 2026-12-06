package audio

import (
	"math"
	"testing"
)

const testRate = 44100

func TestEstimateDelayFindsTheRepeatSpacing(t *testing.T) {
	signal := signalAt(testRate, echoSignal(testRate))

	delay, feedback := EstimateDelay(signal)
	if !delay.Valid() {
		t.Fatal("a three-repeat signal must yield a delay")
	}
	if math.Abs(delay.Value-300) > 20 {
		t.Fatalf("delay = %.1f ms, want 300 ms within 20 ms", delay.Value)
	}
	if !feedback.Valid() {
		t.Fatal("feedback must be measurable from two repeats")
	}
	if feedback.Value < -12 || feedback.Value > -2 {
		t.Fatalf("feedback = %.1f dB, want about -6 dB", feedback.Value)
	}
}

func TestEstimateDelayIsSilentOnASustainedNote(t *testing.T) {
	delay, feedback := EstimateDelay(signalAt(testRate, sine(220, 1, testRate)))
	if delay.Valid() || feedback.Valid() {
		t.Fatalf("delay = %+v feedback = %+v, want unmeasured for a steady note", delay, feedback)
	}
}

func TestEstimateDelayIsSilentOnASmoothDecay(t *testing.T) {
	delay, _ := EstimateDelay(signalAt(testRate, decayingSignal(testRate, 0.15)))
	if delay.Valid() {
		t.Fatalf("delay = %+v, want unmeasured for a smooth decay", delay)
	}
}

func TestEstimateReverbTailMeasuresTheDecay(t *testing.T) {
	const decay = 0.15
	t30, drr := EstimateReverbTail(signalAt(testRate, reverbSignal(testRate, decay)))

	if !t30.Valid() {
		t.Fatal("a decaying note must yield a T30")
	}
	// For e^(-t/decay) the T30 is 60/8.686 * decay, about 1.04 s here.
	want := 60 / 8.686 * decay
	if math.Abs(t30.Value-want) > 0.3 {
		t.Fatalf("T30 = %.2f s, want %.2f s within 0.3 s", t30.Value, want)
	}
	if !drr.Valid() || drr.Value <= 0 {
		t.Fatalf("DRR = %+v, want a positive direct-to-reverb ratio", drr)
	}
}

func TestEstimateReverbTailIsSilentOnASustainedNote(t *testing.T) {
	t30, drr := EstimateReverbTail(signalAt(testRate, sine(440, 1, testRate)))
	if t30.Valid() || drr.Valid() {
		t.Fatalf("T30 = %+v DRR = %+v, want unmeasured for a steady note", t30, drr)
	}
}

func TestEstimateReverbTailIgnoresASmoothStringDecay(t *testing.T) {
	t30, _ := EstimateReverbTail(signalAt(testRate, decayingSignal(testRate, 0.3)))
	if t30.Valid() {
		t.Fatalf("T30 = %+v, want unmeasured without a note-off", t30)
	}
}

func TestEstimateSustainSeparatesDecayFromSustain(t *testing.T) {
	decaying := EstimateSustain(signalAt(testRate, decayingSignal(testRate, 0.3)))
	if !decaying.Valid() {
		t.Fatal("a decaying note must yield a sustain ratio")
	}
	if decaying.Value < 0.1 || decaying.Value > 0.4 {
		t.Fatalf("sustain ratio = %.2f, want between 0.1 and 0.4", decaying.Value)
	}

	sustained := EstimateSustain(signalAt(testRate, sine(220, 1, testRate)))
	if !sustained.Valid() {
		t.Fatal("a steady note must yield a sustain ratio")
	}
	if math.Abs(sustained.Value-1) > 0.15 {
		t.Fatalf("sustain ratio = %.2f, want about 1", sustained.Value)
	}
}

// echoSignal is a 150 ms burst repeated at 300 ms and 600 ms with falling
// levels.
func echoSignal(sampleRate int) []float64 {
	burst := harmonicTone(220, 0.15, sampleRate, func(h int) float64 { return 1 / float64(h) })
	samples := make([]float64, sampleRate)
	addScaled(samples, burst, 0, 1)
	addScaled(samples, burst, int(0.3*float64(sampleRate)), 0.5)
	addScaled(samples, burst, int(0.6*float64(sampleRate)), 0.25)
	return samples
}

// reverbSignal is a 300 ms dry note that stops abruptly, leaving a quieter
// exponential tail.
func reverbSignal(sampleRate int, decaySeconds float64) []float64 {
	samples := make([]float64, sampleRate)
	for i := range samples {
		t := float64(i) / float64(sampleRate)
		level := 1.0
		if t > 0.3 {
			level = 0.25 * math.Exp(-(t-0.3)/decaySeconds)
		}
		samples[i] = level * math.Sin(2*math.Pi*440*t)
	}
	normalize(samples, 0.8)
	return samples
}

// decayingSignal is a tone that decays exponentially from its onset.
func decayingSignal(sampleRate int, decaySeconds float64) []float64 {
	samples := make([]float64, sampleRate)
	for i := range samples {
		t := float64(i) / float64(sampleRate)
		samples[i] = math.Exp(-t/decaySeconds) * math.Sin(2*math.Pi*220*t)
	}
	normalize(samples, 0.8)
	return samples
}

// addScaled adds source into destination at an offset with a gain.
func addScaled(destination, source []float64, offset int, gain float64) {
	for i, value := range source {
		if offset+i >= len(destination) {
			return
		}
		destination[offset+i] += gain * value
	}
}
