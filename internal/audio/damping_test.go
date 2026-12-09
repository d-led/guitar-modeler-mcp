package audio

import (
	"math"
	"math/rand/v2"
	"testing"
)

// renderBandedTail builds a note that stops dead, then a diffuse tail whose two
// bands decay at their own time constants: every band's RT60 is exact by
// construction, so the recovered ratio can be checked against it.
func renderBandedTail(rate int, noteSeconds, lowRT60, highRT60 float64) Signal {
	length := int((noteSeconds + 1.5*math.Max(lowRT60, highRT60)) * float64(rate))
	samples := make([]float64, length)
	addScaled(samples, harmonicTone(220, noteSeconds, rate, func(h int) float64 { return 1 / float64(h) }), 0, 1)

	source := rand.New(rand.NewPCG(7, 11))
	addBand(samples, rate, int(noteSeconds*float64(rate)), lowRT60, reverbLowBandHz, source)
	addBand(samples, rate, int(noteSeconds*float64(rate)), highRT60, reverbHighBandHz, source)
	return signalAt(rate, samples)
}

// addBand adds a decaying sum of sinusoids spread across one band. Noise would
// do, but sinusoids make each band's decay exactly exponential and keep the
// test free of filter design.
func addBand(samples []float64, rate, start int, rt60 float64, band [2]float64, source *rand.Rand) {
	tau := rt60 / 6.907755
	const partials = 32
	for p := 0; p < partials; p++ {
		hz := band[0] + (band[1]-band[0])*source.Float64()
		phase := 2 * math.Pi * source.Float64()
		for i := start; i < len(samples); i++ {
			elapsed := float64(i-start) / float64(rate)
			samples[i] += 0.02 * math.Sin(2*math.Pi*hz*elapsed+phase) * math.Exp(-elapsed/tau)
		}
	}
}

func TestReverbDampingIsOneForATailThatDecaysEvenly(t *testing.T) {
	damping := measureDamping(t, renderBandedTail(testRate, 0.4, 1.2, 1.2))
	t.Logf("equal bands: damping %.2f", damping.Value)
	if !damping.Valid() {
		t.Fatal("a tail with bands must yield a damping ratio")
	}
	if math.Abs(damping.Value-1) > 0.15 {
		t.Fatalf("damping = %.2f, want about 1 for equal bands", damping.Value)
	}
}

func TestReverbDampingFallsWhenTheHighsDieFirst(t *testing.T) {
	damping := measureDamping(t, renderBandedTail(testRate, 0.4, 1.6, 0.6))
	t.Logf("1.6 s low / 0.6 s high: damping %.2f", damping.Value)

	if !damping.Valid() {
		t.Fatal("a damped tail must yield a damping ratio")
	}
	// 0.6 s against 1.6 s is a ratio of 0.375.
	if math.Abs(damping.Value-0.375) > 0.12 {
		t.Fatalf("damping = %.2f, want about 0.38 for a dark tail", damping.Value)
	}
}

func TestReverbDampingIsSilentWithoutANoteOff(t *testing.T) {
	if damping := measureDamping(t, signalAt(testRate, sine(220, 1, testRate))); damping.Valid() {
		t.Fatalf("damping = %+v, want unmeasured for a steady note", damping)
	}
}

func TestDampingIsOnlyReportedWithAMeasuredTail(t *testing.T) {
	// The band path can fit a decay where the whole-signal path finds no tail:
	// after a damped note every band falls away. A ratio then describes the
	// string, not a room, so the profile leaves it out.
	for name, s := range map[string]Signal{
		"steady note":  signalAt(testRate, sine(220, 1, testRate)),
		"smooth decay": signalAt(testRate, decayingSignal(testRate, 0.3)),
		"echo repeats": signalAt(testRate, echoSignal(testRate)),
	} {
		raw, err := EstimateReverbDamping(t.Context(), s)
		if err != nil {
			t.Fatalf("%s: EstimateReverbDamping: %v", name, err)
		}
		t.Logf("%s: raw damping %+v", name, raw)

		fx, err := fxFrom(t.Context(), s, 0)
		if err != nil {
			t.Fatalf("%s: fxFrom: %v", name, err)
		}
		if fx.ReverbRT60S.Valid() {
			t.Fatalf("%s: this fixture was meant to have no tail", name)
		}
		if fx.DampingRatio.Valid() {
			t.Fatalf("%s: damping %+v without a measured tail", name, fx.DampingRatio)
		}
	}
}

func measureDamping(t *testing.T, s Signal) Measurement {
	t.Helper()
	damping, err := EstimateReverbDamping(t.Context(), s)
	if err != nil {
		t.Fatalf("EstimateReverbDamping: %v", err)
	}
	return damping
}
