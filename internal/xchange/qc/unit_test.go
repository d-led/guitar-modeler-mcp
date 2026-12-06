package qc

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/qc"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// The model repository spells units loosely ("dB", "milliseconds", "percent"),
// so the decoder reads them by substring; a parameter with no unit falls back
// to its kind.
func TestUnitOfReadsTheModelSpecUnit(t *testing.T) {
	for _, tc := range []struct {
		spec qc.ParamSpec
		want xchange.Unit
	}{
		{qc.ParamSpec{Units: "dB"}, xchange.UnitDecibel},
		{qc.ParamSpec{Units: "dB", Type: "float"}, xchange.UnitDecibel},
		{qc.ParamSpec{Units: "ms"}, xchange.UnitMillisecond},
		{qc.ParamSpec{Units: "milliseconds"}, xchange.UnitMillisecond},
		{qc.ParamSpec{Units: "Hz"}, xchange.UnitHertz},
		{qc.ParamSpec{Units: "kHz"}, xchange.UnitHertz},
		{qc.ParamSpec{Units: "sec"}, xchange.UnitSecond},
		{qc.ParamSpec{Units: "s"}, xchange.UnitSecond},
		{qc.ParamSpec{Units: "%"}, xchange.UnitPercent},
		{qc.ParamSpec{Units: "percent"}, xchange.UnitPercent},
		{qc.ParamSpec{Type: "switch"}, xchange.UnitIndex},
		{qc.ParamSpec{Type: "list"}, xchange.UnitIndex},
		{qc.ParamSpec{Type: "float"}, xchange.UnitRaw},
	} {
		if got := unitOf(tc.spec); got != tc.want {
			t.Errorf("unitOf(units %q, type %q) = %v, want %v", tc.spec.Units, tc.spec.Type, got, tc.want)
		}
	}
}
