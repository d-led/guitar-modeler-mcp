package audio

import (
	"math"
	"math/rand/v2"
	"testing"
)

// The round-trip tests render a signal from parameters we chose ourselves and
// ask the estimator to recover them. They answer "is this estimator right?"
// without a labelled corpus, and they fail loudly when it is not.

// renderDelay places a dry note shorter than the spacing, then repeats that
// fall by feedbackDB each time, the first one wetMixDB below the dry note.
func renderDelay(rate int, delayMS, feedbackDB, wetMixDB float64) Signal {
	spacing := delayMS / 1000
	note := harmonicTone(220, 0.6*spacing, rate, func(h int) float64 { return 1 / float64(h) })
	gain := math.Pow(10, feedbackDB/20)
	samples := make([]float64, int(spacing*float64(rate)*(float64(len(repeatLevels(feedbackDB, wetMixDB)))+2)))

	addScaled(samples, note, 0, 1) // the dry note
	level := math.Pow(10, wetMixDB/20)
	for k := 1; level >= minRepeatLevel; k++ {
		addScaled(samples, note, int(float64(k)*spacing*float64(rate)), level)
		level *= gain
	}
	return signalAt(rate, samples)
}

// repeatLevels lists the repeat levels a setting produces, so the buffer can be
// made long enough. The dry note is not a repeat.
func repeatLevels(feedbackDB, wetMixDB float64) []float64 {
	gain := math.Pow(10, feedbackDB/20)
	var levels []float64
	for level := math.Pow(10, wetMixDB/20); level >= minRepeatLevel; level *= gain {
		levels = append(levels, level)
	}
	return levels
}

// renderReverb places one note that stops dead, then a diffuse noise tail whose
// level falls at the rt60's slope. Noise, not a tone: a room's tail is not
// periodic.
func renderReverb(rate int, noteSeconds, rt60 float64) Signal {
	samples := make([]float64, int((noteSeconds+1.5*rt60)*float64(rate)))
	note := harmonicTone(220, noteSeconds, rate, func(h int) float64 { return 1 / float64(h) })
	addScaled(samples, note, 0, 1)

	start := int(noteSeconds * float64(rate))
	tau := rt60 / 6.907755 // -60 dB as e^(-t/tau)
	source := rand.New(rand.NewPCG(1, 2))
	for i := start; i < len(samples); i++ {
		elapsed := float64(i-start) / float64(rate)
		samples[i] += 0.08 * (2*source.Float64() - 1) * math.Exp(-elapsed/tau)
	}
	return signalAt(rate, samples)
}

func TestDelayRoundTripRecoversASynthesisedSetting(t *testing.T) {
	cases := []struct{ delayMS, feedbackDB, wetMixDB float64 }{
		{300, -6, -6},
		{120, -3, -10},
		{500, -9, -6},
	}
	for _, want := range cases {
		delay, feedback, mix := EstimateDelay(renderDelay(testRate, want.delayMS, want.feedbackDB, want.wetMixDB))
		t.Logf("wanted %+v, recovered delay %.0f ms, feedback %.1f dB, mix %.1f dB",
			want, delay.Value, feedback.Value, mix.Value)

		if !delay.Valid() {
			t.Fatalf("%+v: no delay recovered", want)
		}
		if math.Abs(delay.Value-want.delayMS) > 0.02*want.delayMS {
			t.Errorf("%+v: delay = %.0f ms", want, delay.Value)
		}
		if !feedback.Valid() || math.Abs(feedback.Value-want.feedbackDB) > 3 {
			t.Errorf("%+v: feedback = %+v", want, feedback)
		}
		if !mix.Valid() || math.Abs(mix.Value-want.wetMixDB) > 3 {
			t.Errorf("%+v: wet mix = %+v", want, mix)
		}
	}
}

func TestDelayIsUnmeasuredWhenTheRepeatsOverlapTheNote(t *testing.T) {
	// Repeats closer together than the note itself are one continuous event,
	// not a sequence. The honest answer is unmeasured, not a guess.
	delay, _, _ := EstimateDelay(renderDelay(testRate, 80, -6, -6))
	if delay.Valid() {
		t.Fatalf("delay = %+v for overlapping repeats", delay)
	}
}

func TestReverbRoundTripRecoversASynthesisedTail(t *testing.T) {
	for _, rt60 := range []float64{0.8, 1.6} {
		recovered, drr := EstimateReverbTail(renderReverb(testRate, 0.4, rt60))
		t.Logf("wanted RT60 %.1f s, recovered %.2f s, DRR %.1f dB", rt60, recovered.Value, drr.Value)

		if !recovered.Valid() {
			t.Fatalf("RT60 %v: no tail recovered", rt60)
		}
		if math.Abs(recovered.Value-rt60) > 0.1*rt60 {
			t.Errorf("RT60 %v: recovered %.2f s", rt60, recovered.Value)
		}
		if !drr.Valid() {
			t.Errorf("RT60 %v: no direct-to-reverb ratio", rt60)
		}
	}
}
