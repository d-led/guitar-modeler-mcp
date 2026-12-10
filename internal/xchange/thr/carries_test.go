package thr

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// TestAModelTakesOnlyWhatItsFamilyMeasures: a chooser asks a model whether its
// own knobs hold a measured value, and the THR's blocks measure in different
// units - an echo counts milliseconds, a modulation counts settings.
func TestAModelTakesOnlyWhatItsFamilyMeasures(t *testing.T) {
	millis := xchange.Param{Name: "Time", Canonical: "time", Unit: xchange.UnitMillisecond, Value: 320}
	percent := xchange.Param{Name: "Feedback", Canonical: "feedback", Unit: xchange.UnitPercent, Value: 40}

	for _, tc := range []struct {
		what  string
		model string
		param xchange.Param
		want  bool
	}{
		{"an echo plays the repeat it was measured at", "Tape", millis, true},
		{"an echo has no resonance to set", "Tape", percent, true},
		{"a reverb counts its own tail, not a repeat", "Hall", millis, false},
		{"a reverb keeps a pre-delay in milliseconds", "Hall",
			xchange.Param{Name: "Pre-Delay", Canonical: "predelay", Unit: xchange.UnitMillisecond, Value: 40}, true},
		{"a modulation's pre-delay is a setting, not a time", "CHORUS",
			xchange.Param{Name: "Pre-Delay", Canonical: "predelay", Unit: xchange.UnitMillisecond, Value: 40}, false},
		{"a modulation keeps a pre-delay as a setting", "CHORUS",
			xchange.Param{Name: "Pre-Delay", Canonical: "predelay", Unit: xchange.UnitPercent, Value: 40}, true},
		{"a model the THR does not have carries nothing", "Not An Effect", millis, false},
	} {
		if got := Carries(tc.model, tc.param); got != tc.want {
			t.Errorf("%s: Carries(%q) = %v, want %v", tc.what, tc.model, got, tc.want)
		}
	}
}

// TestALevelReachesAPercentageKnob: a repeat measured in decibels is a level a
// percentage knob takes, which is what the writer calculates before it places it.
func TestALevelReachesAPercentageKnob(t *testing.T) {
	level := xchange.Param{Name: "Mix", Canonical: "mix", Unit: xchange.UnitDecibel, Value: -6}
	if !Carries("Digital Delay", level) {
		t.Fatal("an echo's mix knob takes a level measured in decibels")
	}
}

// TestTheReportSaysHowAKnobMeasuresDifferently: a reverb's decay knob exists, so
// telling a reader there is no such knob would be wrong - it is measured in
// per cent where the recording measured seconds.
func TestTheReportSaysHowAKnobMeasuresDifferently(t *testing.T) {
	reason, ok := whyNot("Hall", "decay", xchange.Knob{Value: 1.6, Unit: xchange.UnitSecond})
	if !ok || !strings.Contains(reason, "Decay") || !strings.Contains(reason, "seconds") {
		t.Fatalf("reason = %q, %v; want the Decay knob and the unit it reads", reason, ok)
	}
	if _, ok := whyNot("Hall", "feedback", xchange.Knob{Value: 40, Unit: xchange.UnitPercent}); ok {
		t.Fatal("a reverb has no feedback knob, so the plain sentence stands")
	}
}
