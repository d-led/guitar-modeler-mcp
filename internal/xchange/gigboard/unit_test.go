package gigboard

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// A module spec names its unit as free text, and the decoder has to turn that
// into a canonical unit plus the factor that carries the stored number into
// it. Every entry below is a rule a preset author relies on.
func TestUnitOfMapsSpecTextToCanonicalUnit(t *testing.T) {
	for _, tc := range []struct {
		spec      string
		low, high float64
		unit      xchange.Unit
		factor    float64
		why       string
	}{
		{"%", 0, 100, xchange.UnitPercent, 1, "a 0..100 percent range is a percent"},
		{"  dB ", 0, 100, xchange.UnitDecibel, 1, "surrounding space does not change the unit"},
		{"Hz", 20, 20000, xchange.UnitHertz, 1, "hertz needs no scaling"},
		{"kHz", 1, 20, xchange.UnitHertz, 1000, "kilohertz becomes hertz"},
		{"ms", 0, 1000, xchange.UnitMillisecond, 1, "milliseconds need no scaling"},
		{"sec", 0, 5, xchange.UnitSecond, 1, "seconds stay seconds"},
		{"µs", 0, 5000, xchange.UnitMillisecond, 0.001, "microseconds become milliseconds"},
		{"%", 0, 200, xchange.UnitRaw, 1, "a percent range wider than 0..100 stays raw, not a scale the IR would reject"},
		{"bpm", 40, 240, xchange.UnitRaw, 1, "an unknown unit stays raw"},
		{"", 0, 10, xchange.UnitRaw, 1, "a missing unit stays raw"},
	} {
		unit, factor := unitOf(tc.spec, tc.low, tc.high)
		if unit != tc.unit || factor != tc.factor {
			t.Errorf("unitOf(%q, %g, %g) = %v x%g, want %v x%g: %s",
				tc.spec, tc.low, tc.high, unit, factor, tc.unit, tc.factor, tc.why)
		}
	}
}
