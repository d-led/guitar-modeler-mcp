package audio

import (
	"math"
	"testing"
)

func TestEstimateAttackOnALinearRamp(t *testing.T) {
	const sampleRate = 44100
	samples := sine(440, 0.4, sampleRate)
	ramp := int(0.1 * sampleRate)
	for i := 0; i < ramp; i++ {
		samples[i] *= float64(i) / float64(ramp)
	}

	attack := EstimateAttack(signalAt(sampleRate, samples))
	if !attack.Valid() {
		t.Fatal("a ramp must yield an attack time")
	}
	// A 100 ms linear ramp crosses 10% at 10 ms and 90% at 90 ms.
	if attack.Value < 60 || attack.Value > 100 {
		t.Fatalf("attack = %.1f ms, want between 60 and 100 ms", attack.Value)
	}
}

func TestEstimateAttackIsSilentOnSilence(t *testing.T) {
	track := EstimateAttack(signalAt(44100, make([]float64, 44100)))
	if track.Valid() {
		t.Fatalf("attack = %+v, want unmeasured on silence", track)
	}
}

func TestEstimateLoudnessRangeAcrossAnAmplitudeStep(t *testing.T) {
	const sampleRate = 44100
	quiet := sine(440, 0.6, sampleRate)
	normalize(quiet, 0.05)
	loud := sine(440, 0.6, sampleRate)
	normalize(loud, 0.5)
	samples := append(quiet, loud...)

	spread := EstimateLoudnessRange(signalAt(sampleRate, samples))
	if !spread.Valid() {
		t.Fatal("a two-level signal must yield a loudness range")
	}
	// 0.5 / 0.05 is 20 dB.
	if spread.Value < 15 || spread.Value > 25 {
		t.Fatalf("loudness range = %.1f dB, want about 20 dB", spread.Value)
	}
}

func TestEstimateLoudnessRangeNeedsSeveralWindows(t *testing.T) {
	signal := signalAt(44100, sine(440, 0.5, 44100))
	if spread := EstimateLoudnessRange(signal); spread.Valid() {
		t.Fatalf("loudness range = %+v, want unmeasured for a half-second signal", spread)
	}
}

// A long silent run drives the sliding sum of squares below zero by a round-off
// hair. The envelope must read silence there: a NaN poisons every later window,
// and a reverb fit over it reports a room that was never there.
func TestMovingRMSReadsSilenceAfterALoudNote(t *testing.T) {
	samples := make([]float64, 44100)
	copy(samples, sine(220, 0.2, 44100))
	envelope := movingRMS(samples, 441)
	for i := len(samples) / 2; i < len(samples); i++ {
		if math.IsNaN(envelope[i]) || envelope[i] > 1e-9 {
			t.Fatalf("envelope[%d] = %v, want silence", i, envelope[i])
		}
	}
}
