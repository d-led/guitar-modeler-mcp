package xchange

import "testing"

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
