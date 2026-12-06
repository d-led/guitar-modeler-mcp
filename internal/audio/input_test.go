package audio

import (
	"context"
	"testing"
)

func TestParseInputKind(t *testing.T) {
	for _, c := range []struct {
		value string
		want  InputKind
	}{
		{"", InputUnknown},
		{"di", InputDI},
		{" AMP ", InputAmp},
		{"mic", InputMic},
		{"mix", InputMix},
	} {
		got, err := ParseInputKind(c.value)
		if err != nil {
			t.Fatalf("ParseInputKind(%q): %v", c.value, err)
		}
		if got != c.want {
			t.Fatalf("ParseInputKind(%q) = %q, want %q", c.value, got, c.want)
		}
	}

	if _, err := ParseInputKind("stage"); err == nil {
		t.Fatal("an unknown kind must be refused")
	}
}

func TestMixSkipsPitchAndPickup(t *testing.T) {
	profile := analyzeTestMix(t)

	for _, check := range []struct {
		name   string
		failed bool
	}{
		{"class is unknown", profile.Instrument.Class != "unknown"},
		{"f0 is named", profile.Instrument.F0MedianHz.Valid()},
		{"pickup ratio is named", profile.Pickup.Ratio.Valid()},
		{"pickup position is named", profile.Pickup.Position != PositionUnknown},
	} {
		if check.failed {
			t.Fatalf("%s, want the mix to leave it unmeasured", check.name)
		}
	}
	if !contains(profile.Uncertain, "instrument.class") || !contains(profile.Uncertain, "pickup.position") {
		t.Fatalf("uncertain = %v, want the skipped entries named", profile.Uncertain)
	}

	// Tone, dynamics and effects remain meaningful in a mix.
	if !profile.Tone.OctaveBandsDB[1].Valid() {
		t.Fatal("the 125 Hz octave band must still be measured")
	}
	if !profile.Dynamics.AttackMS.Valid() {
		t.Fatal("attack must still be measured")
	}
}

// analyzeTestMix is a bass line with a guitar on top: no single f0.
func analyzeTestMix(t *testing.T) Profile {
	t.Helper()
	bass := harmonicTone(41.2, 2, testRate, func(h int) float64 { return 1 / float64(h) })
	guitar := harmonicTone(207.65, 2, testRate, func(h int) float64 { return 1 / float64(h) })
	samples := make([]float64, len(bass))
	for i := range samples {
		samples[i] = 0.7*bass[i] + 0.3*guitar[i]
	}
	profile, err := Analyze(context.Background(), signalAt(testRate, samples), Provenance{Input: InputMix}, DefaultConfig)
	if err != nil {
		t.Fatalf("analyze mix: %v", err)
	}
	return profile
}

func TestEstimateWorkSkipsPitchForAMix(t *testing.T) {
	signal := signalAt(testRate, sine(220, 2, testRate))
	mix := EstimateWork(signal, Provenance{Input: InputMix}, DefaultConfig)
	mono := EstimateWork(signal, Provenance{}, DefaultConfig)

	if mix.PitchFrames != 0 {
		t.Fatalf("mix pitch frames = %d, want 0", mix.PitchFrames)
	}
	if mix.EstimatedSeconds >= mono.EstimatedSeconds {
		t.Fatalf("mix estimate %.3f s is not below mono estimate %.3f s", mix.EstimatedSeconds, mono.EstimatedSeconds)
	}
}
