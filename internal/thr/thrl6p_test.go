package thr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func TestUnmarshalThrl6pResolvesRealExports(t *testing.T) {
	cases := []struct {
		fixture string
		name    string
		amp     string
		ampKey  string
		cab     string
		thresh  int
	}{
		{"kj1.thrl6p", "kj1", "ACOUSTIC MODERN", "THR10_Aco_Dynamic1", "", 66},
		{"bassd dled.thrl6p", "bassd dled", "BASS BOUTIQUE", "THR10_Bass_Mesa", "", 66},
		{"dled heavy 3.thrl6p", "dled heavy 3", "LEAD MODERN", "THR10X_Brown1", "Vintage 4x12", 65},
		{"dled crunch 4.3.thrl6p", "dled crunch 4.3", "CRUNCH MODERN", "THR10C_Mini", "California 1x12", 60},
	}
	for _, tc := range cases {
		s, err := UnmarshalThrl6p(readFixture(t, tc.fixture))
		if err != nil {
			t.Fatalf("%s: %v", tc.fixture, err)
		}
		if s.Name != tc.name {
			t.Fatalf("%s name = %q, want %q", tc.fixture, s.Name, tc.name)
		}
		if s.Amp != tc.amp {
			t.Fatalf("%s amp = %q, want %q", tc.fixture, s.Amp, tc.amp)
		}
		if ampAsset[s.Amp] != tc.ampKey {
			t.Fatalf("%s amp asset = %q, want %q", tc.fixture, ampAsset[s.Amp], tc.ampKey)
		}
		if s.Cab != tc.cab {
			t.Fatalf("%s cab = %q, want %q", tc.fixture, s.Cab, tc.cab)
		}
		if s.GateParams.Threshold != tc.thresh {
			t.Fatalf("%s gate threshold = %d, want %d", tc.fixture, s.GateParams.Threshold, tc.thresh)
		}
	}
}

// The gate threshold is the one knob stored in decibels: dB = (ui - 100) * 0.96.
// The editor truncates the dB on export, so both the full float and the
// truncated integer must read back to the same 0-100 knob.
func TestGateThresholdDecibelMapping(t *testing.T) {
	for ui, truncated := range map[int]int{
		66: -32,
		65: -33,
		60: -38,
	} {
		if got := gateThresh(ui); got != float64(ui-100)*0.96 {
			t.Fatalf("gateThresh(%d) = %v, want %v", ui, got, float64(ui-100)*0.96)
		}
		if got := ungateThresh(gateThresh(ui)); got != ui {
			t.Fatalf("ungateThresh(gateThresh(%d)) = %d, want %d", ui, got, ui)
		}
		if got := ungateThresh(float64(truncated)); got != ui {
			t.Fatalf("ungateThresh(%d) = %d, want %d", truncated, got, ui)
		}
	}
}

// A preset that leaves a knob unset writes the noon default (50%), not zero.
func TestMarshalThrl6pWritesNoonForUnset(t *testing.T) {
	s := NewSpec()
	s.Name = "Fresh"
	s.Amp = "CLEAN CLASSIC"
	out := string(MarshalThrl6p(s))
	for _, want := range []string{
		`"schema": "L6Preset"`,
		`"device": 2359296`,
		`"@asset": "THR10C_Deluxe"`,
		`"@asset": "speakerSimulator"`,
		`"SpkSimType": 16`,
		`"Drive": 0.5`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
}

// A reverb nobody gave a pre-delay starts straight away, and a delay nobody
// gave a time still repeats after half a second.
func TestTheTimeKnobsNobodySetGetAChosenValue(t *testing.T) {
	// given a spec with a reverb and a delay, and no time on either
	s := NewSpec()
	s.Name = "Times Unsaid"
	s.Reverb = "Hall"
	s.Echo = "Tape"

	// when the preset is written
	back, err := UnmarshalThrl6p(MarshalThrl6p(s))
	if err != nil {
		t.Fatalf("unmarshal the written preset: %v", err)
	}

	// then the reverb has no pre-delay and the echo repeats at half a second
	if back.ReverbParams.PreDelay != 0 {
		t.Errorf("the unset reverb pre-delay reads back as %d ms, want 0", back.ReverbParams.PreDelay)
	}
	if back.EchoParams.Time != 500 {
		t.Errorf("the unset echo time reads back as %d ms, want 500", back.EchoParams.Time)
	}
}

// A real export must survive a decode → encode → decode round trip at the
// 0-100 knob scale, even though the stored floats are quantized.
func TestThrl6pRoundTrip(t *testing.T) {
	for _, fixture := range []string{
		"kj1.thrl6p",
		"bassd dled.thrl6p",
		"dled heavy 3.thrl6p",
		"dled crunch 4.3.thrl6p",
	} {
		first, err := UnmarshalThrl6p(readFixture(t, fixture))
		if err != nil {
			t.Fatalf("%s first unmarshal: %v", fixture, err)
		}
		again, err := UnmarshalThrl6p(MarshalThrl6p(first))
		if err != nil {
			t.Fatalf("%s second unmarshal: %v", fixture, err)
		}
		if again != first {
			t.Fatalf("%s round trip mismatch:\n got %+v\nwant %+v", fixture, again, first)
		}
	}
}

// The cabinet list is ordered by the SpkSimType index the preset stores, so a
// cabinet's position in the catalog always matches the index the writer
// encodes — the display list and the file encoding share one source of truth.
func TestCabDisplayOrderMatchesSpkSimTypeIndex(t *testing.T) {
	if len(thrCabs) != len(cabSpkSimType) {
		t.Fatalf("thrCabs has %d entries, cabSpkSimType has %d", len(thrCabs), len(cabSpkSimType))
	}
	for i, c := range thrCabs {
		id, ok := cabSpkSimType[c.Name]
		if !ok {
			t.Fatalf("cab %q is missing from cabSpkSimType", c.Name)
		}
		if id != i {
			t.Fatalf("cab %q sits at display position %d but its SpkSimType is %d", c.Name, i, id)
		}
	}
}

// A tempo a person gave is stored where the preset keeps it, and a preset
// without one keeps the 110 every real export carries.
func TestTheTempoGetsStoredWhenSomebodySaidIt(t *testing.T) {
	said := NewSpec()
	said.Name = "At Ninety Six"
	said.Tempo = 96
	unstored, err := UnmarshalThrl6p(MarshalThrl6p(said))
	if err != nil {
		t.Fatalf("unmarshal the written preset: %v", err)
	}
	if unstored.Tempo != 96 {
		t.Errorf("the preset should keep the tempo it was given, got %d", unstored.Tempo)
	}

	silent := NewSpec()
	silent.Name = "Nobody Said"
	kept, err := UnmarshalThrl6p(MarshalThrl6p(silent))
	if err != nil {
		t.Fatalf("unmarshal the written preset: %v", err)
	}
	if kept.Tempo != thrl6pTempo {
		t.Errorf("an unset tempo should stay at the device's own %d, got %d", thrl6pTempo, kept.Tempo)
	}
}
