package audio

import (
	"math"
	"testing"
)

// interSampleTone is a quarter-rate cosine placed halfway between the samples:
// every sample reads 0.7071, but the waveform itself reaches 1.0 between them.
func interSampleTone(seconds float64, sampleRate int) []float64 {
	out := make([]float64, int(seconds*float64(sampleRate)))
	for i := range out {
		out[i] = math.Cos(math.Pi/2*float64(i) + math.Pi/4)
	}
	return out
}

// twoLevelTone is quietSeconds of a sine at quietAmplitude followed by the
// same tone at loudAmplitude.
func twoLevelTone(hz, quietSeconds, loudSeconds, quietAmplitude, loudAmplitude float64, sampleRate int) []float64 {
	quiet := scale(sine(hz, quietSeconds, sampleRate), quietAmplitude)
	loud := scale(sine(hz, loudSeconds, sampleRate), loudAmplitude)
	return append(quiet, loud...)
}

func scale(samples []float64, factor float64) []float64 {
	out := make([]float64, len(samples))
	for i, sample := range samples {
		out[i] = sample * factor
	}
	return out
}

func TestKWeightingReproducesTheStandardAt48k(t *testing.T) {
	filter := kWeightingFilter(48000)

	assertBiquad(t, "shelf", filter.shelf, biquad{
		b0: 1.53512485958697, b1: -2.69169618940638, b2: 1.19839281085285,
		a1: -1.69065929318241, a2: 0.73248077421585,
	})
	assertBiquad(t, "high-pass", filter.highPass, biquad{
		b0: 1, b1: -2, b2: 1,
		a1: -1.99004745483398, a2: 0.99007225036621,
	})
}

func assertBiquad(t *testing.T, name string, got, want biquad) {
	t.Helper()
	if !closeEnough(got.b0, want.b0) || !closeEnough(got.b1, want.b1) || !closeEnough(got.b2, want.b2) ||
		!closeEnough(got.a1, want.a1) || !closeEnough(got.a2, want.a2) {
		t.Fatalf("%s = %+v, want the BS.1770 table %+v", name, got, want)
	}
}

func closeEnough(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

func TestFullScaleSineReadsMinusThreeLUFS(t *testing.T) {
	for _, rate := range []int{44100, 48000} {
		loudness := EstimateLoudness(signalAt(rate, sine(1000, 2, rate)))
		if got := loudness.IntegratedLUFS.Value; math.Abs(got-(-3.01)) > 0.3 {
			t.Fatalf("%d Hz: integrated loudness = %.2f LUFS, want about -3.01", rate, got)
		}
	}
}

func TestDualMonoReadsThreeLUHotterThanOneChannel(t *testing.T) {
	const rate = 44100
	tone := sine(1000, 2, rate)
	mono := EstimateLoudness(signalAt(rate, tone))
	stereo := EstimateLoudness(Signal{SampleRate: rate, Samples: tone, Left: tone, Right: tone})

	rise := stereo.IntegratedLUFS.Value - mono.IntegratedLUFS.Value
	if math.Abs(rise-3.01) > 0.1 {
		t.Fatalf("dual mono is %.2f LU above one channel, want 3.01", rise)
	}
}

func TestSilenceAndAWindowShorterThanABlockHaveNoLoudness(t *testing.T) {
	silence := EstimateLoudness(signalAt(44100, make([]float64, 44100)))
	if silence.IntegratedLUFS.Valid() || silence.TruePeakDBTP.Valid() {
		t.Fatalf("silence reported %+v, want nothing", silence)
	}
	tooShort := EstimateLoudness(signalAt(44100, sine(1000, 0.2, 44100)))
	if tooShort.IntegratedLUFS.Valid() {
		t.Fatalf("a 200 ms sample reported integrated loudness %v, want unmeasured", tooShort.IntegratedLUFS)
	}
}

func TestTruePeakSeesThePeakBetweenTheSamples(t *testing.T) {
	signal := signalAt(44100, interSampleTone(1, 44100))
	if samplePeak := 20 * math.Log10(peakOfSlice(signal.Samples)); math.Abs(samplePeak-(-3.01)) > 0.1 {
		t.Fatalf("sample peak = %.2f dBFS, want about -3.01 for this test to mean anything", samplePeak)
	}

	loudness := EstimateLoudness(signal)
	if got := loudness.TruePeakDBTP.Value; math.Abs(got) > 0.3 {
		t.Fatalf("true peak = %.2f dBTP, want about 0 dBTP between the samples", got)
	}
}

func TestTruePeakIsNeverBelowTheSamplePeak(t *testing.T) {
	signal := signalAt(44100, scale(sine(663, 1, 44100), 0.5))
	loudness := EstimateLoudness(signal)

	if got := loudness.TruePeakDBTP.Value; math.Abs(got-(-6.02)) > 0.3 {
		t.Fatalf("true peak = %.2f dBTP, want about -6.02", got)
	}
	if loudness.TruePeakDBTP.Value < 20*math.Log10(peakOfSlice(signal.Samples)) {
		t.Fatalf("true peak %v is below the sample peak", loudness.TruePeakDBTP.Value)
	}
}

func TestTruePeakTakesTheLoudestChannel(t *testing.T) {
	const rate = 44100
	loud := scale(sine(300, 1, rate), 0.8)
	quiet := scale(sine(300, 1, rate), 0.1)
	mixed := make([]float64, len(loud))
	for i := range mixed {
		mixed[i] = (loud[i] + quiet[i]) / 2
	}

	loudness := EstimateLoudness(Signal{SampleRate: rate, Samples: mixed, Left: loud, Right: quiet})
	if got := loudness.TruePeakDBTP.Value; got < -2 {
		t.Fatalf("true peak = %.2f dBTP, want the loud channel's peak near -1.94", got)
	}
}

func TestLoudnessRangeFollowsTheTwoLevels(t *testing.T) {
	const rate = 44100
	signal := signalAt(rate, twoLevelTone(1000, 6, 6, 0.5/math.Sqrt(10), 0.5, rate))

	loudness := EstimateLoudness(signal)
	if got := loudness.RangeLU.Value; math.Abs(got-10) > 1.5 {
		t.Fatalf("loudness range = %.1f LU, want about 10", got)
	}
	// A half-scale sine reads -3.01 LUFS below a full-scale one, so the loud
	// level here is -9.02 LUFS.
	if got := loudness.ShortTermMaxLUFS.Value; math.Abs(got-(-9.02)) > 0.5 {
		t.Fatalf("short-term maximum = %.2f LUFS, want the loud level near -9.02", got)
	}
	if loudness.ShortTermMaxLUFS.Value <= loudness.IntegratedLUFS.Value {
		t.Fatalf("short-term maximum %.2f is not above the integrated %.2f",
			loudness.ShortTermMaxLUFS.Value, loudness.IntegratedLUFS.Value)
	}
}

func peakOfSlice(samples []float64) float64 {
	peak := 0.0
	for _, sample := range samples {
		peak = math.Max(peak, math.Abs(sample))
	}
	return peak
}
