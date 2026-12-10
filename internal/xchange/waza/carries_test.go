package waza

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// TestARepeatAndATailAreDifferentKnobs: the Air's delay counts milliseconds and
// its reverb counts seconds, so a chooser can tell a measured repeat from a
// measured tail instead of filing either on the first model with the right tag.
func TestARepeatAndATailAreDifferentKnobs(t *testing.T) {
	repeat := xchange.Param{Name: "Time", Canonical: "time", Unit: xchange.UnitMillisecond, Value: 320}
	tail := xchange.Param{Name: "Time", Canonical: "time", Unit: xchange.UnitSecond, Value: 1.8}

	if !Carries("DIGITAL DELAY", repeat) {
		t.Fatal("a delay takes a repeat measured in milliseconds")
	}
	if Carries("DIGITAL DELAY", tail) {
		t.Fatal("a delay counts no tail in seconds")
	}
	if !Carries("HALL REVERB", tail) {
		t.Fatal("a reverb takes a tail measured in seconds")
	}
	if Carries("HALL REVERB", repeat) {
		t.Fatal("a reverb counts no repeat in milliseconds")
	}
}

// TestAModelWithoutTheKnobTakesNothing: a booster sets a drive and a tone, and
// has no repeat to place a measured time on.
func TestAModelWithoutTheKnobTakesNothing(t *testing.T) {
	repeat := xchange.Param{Name: "Time", Canonical: "time", Unit: xchange.UnitMillisecond, Value: 320}
	if Carries("RAT", repeat) {
		t.Fatal("a booster must not claim it takes a repeat time")
	}
	gain := xchange.Param{Name: "Gain", Canonical: "gain", Unit: xchange.UnitPercent, Value: 60}
	if !Carries("RAT", gain) {
		t.Fatal("a booster takes a drive setting")
	}
}

// TestASHaredModulationBlockTakesWhatItIsGiven: the MOD and FX models store the
// values under their own names, so either takes a measured setting - the two
// blocks draw from one catalog.
func TestASHaredModulationBlockTakesWhatItIsGiven(t *testing.T) {
	rate := xchange.Param{Name: "Rate", Canonical: "speed", Unit: xchange.UnitPercent, Value: 30}
	if !Carries("CHORUS", rate) {
		t.Fatal("the shared MOD/FX block holds a measured rate")
	}
	if !Carries("COMP", rate) {
		t.Fatal("a model in the shared catalog answers like the catalog it comes from")
	}
}
