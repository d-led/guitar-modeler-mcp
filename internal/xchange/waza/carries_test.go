package waza

import (
	"strings"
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

// TestABlockNamesWhatItIgnored: a delay has no tail knob, so a decay handed to it
// must be named as staying behind instead of being reported as copied at its
// value by a block that never reads it.
func TestABlockNamesWhatItIgnored(t *testing.T) {
	e := &Encoded{}
	block := xchange.Block{Model: "MODULATE"}
	k := xchange.Knobs{
		"time":  {Value: 320, Unit: xchange.UnitMillisecond},
		"decay": {Value: 1.6, Unit: xchange.UnitSecond},
	}

	e.noteKnobs(block, "delay", "delay", k)

	if len(e.Verbatim) != 1 || e.Verbatim[0] != "MODULATE.time" {
		t.Fatalf("verbatim = %v, want the delay's time and only that", e.Verbatim)
	}
	if len(e.Lost) != 1 || !strings.Contains(e.Lost[0], "decay") {
		t.Fatalf("lost = %v, want the decay named as staying behind", e.Lost)
	}
}

// TestAReversMeasureIsNamedWithTheUnitItReads: the Air's reverb counts its tail in
// seconds, so a time handed to it in milliseconds says why it did not fit.
func TestAReversMeasureIsNamedWithTheUnitItReads(t *testing.T) {
	reason, ok := whyNot("HALL REVERB", "time", xchange.Knob{Value: 320, Unit: xchange.UnitMillisecond})
	if !ok || !strings.Contains(reason, "Time") || !strings.Contains(reason, "seconds") {
		t.Fatalf("reason = %q, %v; want the Time knob and the unit it reads", reason, ok)
	}
}

// TestAnAmpOutputReachesTheVolumeKnob: a source may call the amp's output level
// either name, and the writer places both on the Air's Volume, so neither may be
// reported as a value the amp left behind.
func TestAnAmpOutputReachesTheVolumeKnob(t *testing.T) {
	e := &Encoded{}
	block := xchange.Block{Model: "CRUNCH"}
	e.noteKnobs(block, "amp", "amp", xchange.Knobs{"master": {Value: 70, Unit: xchange.UnitPercent}})

	if len(e.Lost) != 0 {
		t.Fatalf("lost = %v, want the output level placed on the Volume knob", e.Lost)
	}
	if len(e.Verbatim) != 1 || e.Verbatim[0] != "CRUNCH.master" {
		t.Fatalf("verbatim = %v, want the output named as copied", e.Verbatim)
	}
}
