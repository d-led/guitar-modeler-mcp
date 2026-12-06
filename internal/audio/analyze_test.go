package audio

import (
	"context"
	"math"
	"testing"
)

func TestAnalyzeABassSample(t *testing.T) {
	signal := signalAt(44100, harmonicTone(41.2, 1.5, 44100, func(h int) float64 {
		return math.Abs(math.Sin(math.Pi*float64(h)*0.11)) / float64(h)
	}))

	profile, err := Analyze(context.Background(), signal, Provenance{}, DefaultConfig)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if profile.Instrument.Class != "bass" {
		t.Fatalf("class = %q, want bass", profile.Instrument.Class)
	}
	if profile.Pickup.Position != PositionBridge {
		t.Fatalf("position = %q (ratio %.3f), want bridge", profile.Pickup.Position, profile.Pickup.Ratio.Value)
	}
	if !profile.Dynamics.AttackMS.Valid() {
		t.Fatal("attack must be measured")
	}
	if !profile.Tone.OctaveBandsDB[1].Valid() {
		t.Fatal("the 125 Hz octave band must be measured")
	}
	if !profile.Gain.SpectralFlatness.Valid() {
		t.Fatal("spectral flatness must be measured")
	}
	if !profile.Instrument.F0MedianHz.Valid() {
		t.Fatal("median f0 must be measured")
	}
}

func TestAnalyzeAGuitarSample(t *testing.T) {
	signal := signalAt(44100, harmonicTone(329.63, 1, 44100, func(h int) float64 {
		return math.Abs(math.Sin(math.Pi*float64(h)*0.239)) / float64(h)
	}))

	profile, err := Analyze(context.Background(), signal, Provenance{}, DefaultConfig)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if profile.Instrument.Class != "guitar" {
		t.Fatalf("class = %q, want guitar", profile.Instrument.Class)
	}
	if profile.Pickup.Position != PositionNeck {
		t.Fatalf("position = %q (ratio %.3f), want neck", profile.Pickup.Position, profile.Pickup.Ratio.Value)
	}
}

func TestAnalyzeCarriesTheDeliveryLevel(t *testing.T) {
	signal := signalAt(44100, sine(1000, 2, 44100))

	profile, err := Analyze(context.Background(), signal, Provenance{}, DefaultConfig)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if got := profile.Loudness.IntegratedLUFS.Value; math.Abs(got-(-3.01)) > 0.3 {
		t.Fatalf("integrated loudness = %.2f LUFS, want about -3.01", got)
	}
	if got := profile.Loudness.TruePeakDBTP.Value; math.Abs(got-0) > 0.3 {
		t.Fatalf("true peak = %.2f dBTP, want about 0", got)
	}
}

func TestAnalyzeAsksForUnmeasuredContext(t *testing.T) {
	signal := signalAt(44100, sine(440, 1, 44100))
	profile, err := Analyze(context.Background(), signal, Provenance{}, DefaultConfig)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}

	// A pure sine carries no comb, so the position cannot be asserted.
	if !contains(profile.Uncertain, "pickup.position") {
		t.Fatalf("uncertain = %v, want pickup.position", profile.Uncertain)
	}
	if !contains(profile.Uncertain, "provenance.input") {
		t.Fatalf("uncertain = %v, want provenance.input", profile.Uncertain)
	}
	if missing := profile.Missing(); !contains(missing, "fx.delay_ms") {
		t.Fatalf("missing = %v, want the unmeasured delay", missing)
	}
}

func TestAnalyzeRejectsAnInvalidSignal(t *testing.T) {
	if _, err := Analyze(context.Background(), Signal{}, Provenance{}, DefaultConfig); err == nil {
		t.Fatal("a signal without samples or a rate must fail")
	}
	if _, err := Analyze(context.Background(), Signal{SampleRate: 44100}, Provenance{}, DefaultConfig); err == nil {
		t.Fatal("an empty signal must fail")
	}
}

func TestTuningCentsReadsTheDeviationFromEqualTemperament(t *testing.T) {
	if cents := tuningCents(440); math.Abs(cents) > 1 {
		t.Fatalf("A440 = %.1f cents, want 0", cents)
	}
	if cents := tuningCents(466.164); math.Abs(cents) > 1 {
		t.Fatalf("A#4 = %.1f cents, want 0", cents)
	}
	if cents := tuningCents(452); cents < 40 || cents > 55 {
		t.Fatalf("452 Hz = %.1f cents, want about +47", cents)
	}
}
