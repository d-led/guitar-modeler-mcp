package audio

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
)

func TestUnmeasuredIsNotAMeasuredZero(t *testing.T) {
	if (Measurement{}).Valid() {
		t.Fatal("a zero measurement must read as unmeasured")
	}
	zero := Measured(0, 0.8)
	if !zero.Valid() {
		t.Fatal("a measured zero must read as measured")
	}
	if zero.Value != 0 {
		t.Fatalf("measured zero value = %v, want 0", zero.Value)
	}
}

func TestFeatureNamesAreUniqueAndStableLength(t *testing.T) {
	names := FeatureNames()
	if len(names) != 43 {
		t.Fatalf("feature count = %d, want 43", len(names))
	}
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if name == "" {
			t.Fatal("empty feature name")
		}
		if seen[name] {
			t.Fatalf("duplicate feature name %q", name)
		}
		seen[name] = true
	}
}

func TestVectorFollowsFeatureOrder(t *testing.T) {
	p := Profile{Gain: Gain{HarmonicRichnessDB: Measured(7.2, 0.9)}}
	names := FeatureNames()
	values := p.Vector()
	confidences := p.Confidences()

	if len(values) != len(names) || len(confidences) != len(names) {
		t.Fatalf("vector=%d confidences=%d names=%d, want equal", len(values), len(confidences), len(names))
	}
	index := indexOf(t, names, "gain.harmonic_richness_db")
	if values[index] != 7.2 {
		t.Fatalf("harmonic richness = %v, want 7.2", values[index])
	}
	if confidences[index] != 0.9 {
		t.Fatalf("harmonic richness confidence = %v, want 0.9", confidences[index])
	}
	for i, value := range values {
		if i != index && !math.IsNaN(value) {
			t.Fatalf("%s = %v, want NaN for unmeasured", names[i], value)
		}
	}
}

func TestMissingAndLowConfidenceNameTheirEntries(t *testing.T) {
	p := Profile{
		Pickup: Pickup{
			Ratio:       Measured(0.15, 0.4),
			ResonanceHz: Measured(2900, 0.9),
		},
	}

	if missing := p.Missing(); !contains(missing, "fx.delay_ms") {
		t.Fatalf("missing = %v, want it to include fx.delay_ms", missing)
	}
	if weak := p.LowConfidence(0.5); !contains(weak, "pickup.ratio") {
		t.Fatalf("low confidence = %v, want it to include pickup.ratio", weak)
	}
	if weak := p.LowConfidence(0.5); contains(weak, "pickup.resonance_hz") {
		t.Fatalf("low confidence = %v, must not include a confident entry", weak)
	}
	if missing := p.Missing(); contains(missing, "pickup.ratio") {
		t.Fatalf("missing = %v, must not include a measured entry", missing)
	}
}

func TestPositionFromRatio(t *testing.T) {
	cases := []struct {
		name string
		rho  float64
		want PickupPosition
	}{
		{"strat bridge", 0.062, PositionBridge},
		{"bass bridge", 0.11, PositionBridge},
		{"strat middle", 0.147, PositionMiddle},
		{"bass middle", 0.17, PositionMiddle},
		{"bass neck", 0.22, PositionNeck},
		{"strat neck", 0.239, PositionNeck},
		{"outside the model", 0.5, PositionUnknown},
		{"no ratio", math.NaN(), PositionUnknown},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := PositionFromRatio(c.rho); got != c.want {
				t.Fatalf("PositionFromRatio(%v) = %q, want %q", c.rho, got, c.want)
			}
		})
	}
}

func TestProfileJSONRoundTrip(t *testing.T) {
	want := Profile{
		Provenance: Provenance{Input: "di", PickupPosition: "neck", Note: "low E"},
		Instrument: Instrument{
			Class:           "bass",
			ClassConfidence: 0.91,
			F0MedianHz:      Measured(82.4, 0.95),
		},
		Pickup: Pickup{
			Ratio:       Measured(0.22, 0.7),
			Position:    PositionNeck,
			ResonanceHz: Measured(2900, 0.8),
		},
		FX: FX{DelayMS: Measured(380, 0.7)},
	}

	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got Profile
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip = %+v, want %+v", got, want)
	}
}

func indexOf(t *testing.T, names []string, name string) int {
	t.Helper()
	for i, known := range names {
		if known == name {
			return i
		}
	}
	t.Fatalf("%q not in feature names", name)
	return -1
}

func contains(names []string, name string) bool {
	for _, known := range names {
		if known == name {
			return true
		}
	}
	return false
}
