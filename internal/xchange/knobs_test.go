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
		{Name: "Rate", Canonical: "rate", Unit: UnitHertz, Value: 5,
			Raw: RawValue{Value: 5, Min: 5, Max: 5, Curve: CurveLinear}},
		{Name: "Mix", Canonical: "mix", Unit: UnitPercent, Value: 40,
			Raw: RawValue{Value: 40, Min: 40, Max: 40, Curve: CurveLinear}},
	}}

	knobs, lost := Carry(block, []string{"feedback", "rate", "mix"})

	if knob, ok := knobs["mix"]; !ok || knob.Value != 40 {
		t.Fatalf("mix = %+v, want the percentage it is", knob)
	}
	if knob, ok := knobs["feedback"]; !ok || knob.Unit != UnitPercent || knob.Value < 49 || knob.Value > 51 {
		t.Fatalf("feedback = %+v, want about 50 per cent: minus 6 dB per repeat returns half the signal", knob)
	}
	if len(lost) != 1 || !strings.Contains(lost[0], "rate = 5 Hz") {
		t.Fatalf("lost = %v, want the rate named once", lost)
	}
}

// TestAValueIsWrittenTheWayAPersonReadsIt: a report carries numbers a player reads,
// so a decay is 1.03 s and not 1.0270379156221006 s, while a whole number keeps no
// decimals at all.
func TestAValueIsWrittenTheWayAPersonReadsIt(t *testing.T) {
	cases := map[float64]string{
		1.0270379156221006: "1.03",
		1.6:                "1.6",
		469.0:              "469",
		0.0:                "0",
		-6.25:              "-6.25",
	}
	for value, want := range cases {
		if got := ReadableValue(value); got != want {
			t.Errorf("ReadableValue(%v) = %q, want %q", value, got, want)
		}
	}
}

// TestASelectorTravelsWithinOneFamily: an index is a position in a device's own
// list, so it only means something where the two devices share that list - which
// is the case within one family, where a Mooer preset's subdivision or a cab's mic
// is the same entry on both sides. Across devices it is named for what it is,
// rather than as a knob the target has not got.
func TestASelectorTravelsWithinOneFamily(t *testing.T) {
	block := Block{Model: "DIGITAL", Params: []Param{
		{Name: "Subdivision", Canonical: "subdivision", Unit: UnitIndex, Value: 6,
			Raw: RawValue{Value: 6, Min: 0, Max: 9, Curve: CurveLinear}},
	}}

	knobs, lost := CarryFor(block, []string{"subdivision"}, true)
	if len(lost) != 0 {
		t.Fatalf("lost = %v, want none: both devices count the same list", lost)
	}
	if knob := knobs["subdivision"]; knob.Unit != UnitIndex || knob.Value != 6 {
		t.Fatalf("subdivision = %+v, want the index kept", knob)
	}

	_, lost = CarryFor(block, []string{"subdivision"}, false)
	if len(lost) != 1 || !strings.Contains(lost[0], "subdivision") {
		t.Fatalf("lost = %v, want the index named once", lost)
	}
	if strings.Contains(lost[0], "no knob") {
		t.Fatalf("lost = %q: the target has a Subdivision knob, the index is what does not travel", lost[0])
	}
}
