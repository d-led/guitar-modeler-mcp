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

	if profile.Instrument.Class != "unknown" {
		t.Fatalf("class = %q, want unknown for a mix", profile.Instrument.Class)
	}
	if profile.Instrument.F0MedianHz.Valid() {
		t.Fatalf("f0 = %+v, want unmeasured for a mix", profile.Instrument.F0MedianHz)
	}
	if profile.Pickup.Ratio.Valid() || profile.Pickup.Position != PositionUnknown {
		t.Fatalf("pickup = %+v, want unmeasured for a mix", profile.Pickup)
	}

	// Tone, dynamics and effects remain meaningful in a mix.
	if !profile.Tone.OctaveBandsDB[1].Valid() {
		t.Fatal("the 125 Hz octave band must still be measured")
	}
	if !profile.Dynamics.AttackMS.Valid() {
		t.Fatal("attack must still be measured")
	}
	if !contains(profile.Uncertain, "instrument.class") || !contains(profile.Uncertain, "pickup.position") {
		t.Fatalf("uncertain = %v, want the skipped entries named", profile.Uncertain)
	}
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
