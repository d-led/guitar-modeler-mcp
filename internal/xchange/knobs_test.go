package xchange

import (
	"strings"
	"testing"
)

// An amplifier's output level is Master on some devices and Volume (canonical
// "level") on others, so a mapped preset must not lose it to the name.
func TestAmpOutputReadsEitherName(t *testing.T) {
	cases := []struct {
		name  string
		knobs Knobs
		want  int
		ok    bool
	}{
		{"master", Knobs{"master": {Value: 55, Unit: UnitPercent}}, 55, true},
		{"volume", Knobs{"level": {Value: 62, Unit: UnitPercent}}, 62, true},
		{"both", Knobs{"master": {Value: 55, Unit: UnitPercent}, "level": {Value: 62, Unit: UnitPercent}}, 55, true},
		{"wrong unit", Knobs{"level": {Value: 400, Unit: UnitMillisecond}}, 0, false},
		{"absent", Knobs{}, 0, false},
	}
	for _, c := range cases {
		got, ok := c.knobs.AmpOutput()
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("%s: AmpOutput = %d, %v; want %d, %v", c.name, got, ok, c.want, c.ok)
		}
	}
}

// A value the device has no field for is named, not dropped: a reader has to be
// able to tell the number the module plays from the number the recording
// measured.
func TestCarryNamesTheValuesItCannotPlace(t *testing.T) {
	block := Block{Model: "Wet", Params: []Param{
		{Name: "Feedback", Canonical: "feedback", Unit: UnitDecibel, Value: -6,
			Raw: RawValue{Value: -6, Min: -6, Max: -6, Curve: CurveLinear}},
		{Name: "Mix", Canonical: "mix", Unit: UnitPercent, Value: 40,
			Raw: RawValue{Value: 40, Min: 40, Max: 40, Curve: CurveLinear}},
	}}

	knobs, lost := Carry(block, []string{"feedback", "mix"})

	if knob, ok := knobs["mix"]; !ok || knob.Value != 40 {
		t.Fatalf("mix = %+v, want the percentage it is", knob)
	}
	if len(lost) != 1 || !strings.Contains(lost[0], "feedback = -6 dB") {
		t.Fatalf("lost = %v, want the level named once", lost)
	}
}
