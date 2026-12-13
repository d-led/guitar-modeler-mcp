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

// TestTheSecondModelOfAFamilyDecidesItsOwnKnobs: THR Remote's spring reverb has
// a length, a tone and a mix - no Pre-Delay, and no Level on any reverb. A
// mapping that offered those would carry a value the preset file cannot store.
func TestTheSecondModelOfAFamilyDecidesItsOwnKnobs(t *testing.T) {
	predelay := xchange.Param{Name: "Pre-Delay", Canonical: "predelay", Unit: xchange.UnitMillisecond, Value: 40}
	level := xchange.Param{Name: "Level", Canonical: "level", Unit: xchange.UnitPercent, Value: 40}
	for _, model := range []string{"Spring", "Hall", "Plate", "Room"} {
		if Carries(model, level) {
			t.Errorf("%s: no THR reverb has a Level knob", model)
		}
	}
	if Carries("Spring", predelay) {
		t.Error("Spring has no Pre-Delay knob; only Hall, Plate and Room do")
	}
	for _, model := range []string{"Hall", "Plate", "Room"} {
		if !Carries(model, predelay) {
			t.Errorf("%s keeps a pre-delay in milliseconds", model)
		}
	}
	// The EFFECT models differ the same way: a flanger has no feedback, a
	// phaser no depth, and only the chorus has a pre-delay.
	if Carries("FLANGER", xchange.Param{Name: "Feedback", Canonical: "feedback", Unit: xchange.UnitPercent, Value: 40}) {
		t.Error("a flanger has no Feedback knob")
	}
	if Carries("PHASER", xchange.Param{Name: "Depth", Canonical: "depth", Unit: xchange.UnitPercent, Value: 40}) {
		t.Error("a phaser has no Depth knob")
	}
	if !Carries("CHORUS", xchange.Param{Name: "Depth", Canonical: "depth", Unit: xchange.UnitPercent, Value: 40}) {
		t.Error("a chorus has a Depth knob")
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
	// The spring's length knob is called Reverb, and its tone knob is real too.
	if reason, ok := whyNot("Spring", "tone", xchange.Knob{Value: 6000, Unit: xchange.UnitHertz}); !ok || !strings.Contains(reason, "Tone") {
		t.Fatalf("reason = %q, %v; want the spring's Tone knob named", reason, ok)
	}
}
