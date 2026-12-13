package thr

import (
	"strings"
	"testing"
)

// The three knobs a THR preset's loudness sits on, and where each stands: the
// point of the report is to answer "why is this quieter than my other presets".
func TestLevelBudgetNamesTheKnobsWithRoomAndTheOneStarving(t *testing.T) {
	s := NewSpec()
	s.Amp = "CLEAN CLASSIC"
	s.AmpParams.Gain = 40
	s.AmpParams.Master = 100
	s.Compressor = true
	s.CompParams.Level = 100

	budget := LevelBudgetOf(s)
	if budget.Drive != 40 || budget.Master != 100 || budget.CompressorLevel != 100 {
		t.Fatalf("budget = %+v, want the three knobs it was given", budget)
	}
	if len(budget.Short) != 1 || budget.Short[0] != "drive" {
		t.Fatalf("short = %v, want the drive named: 40 is under noon", budget.Short)
	}
	if !strings.Contains(budget.Note, "starving") {
		t.Fatalf("note = %q, want the drive named as the cause of a quiet patch", budget.Note)
	}
}

// A drive that is healthy and a master with room left: the report says where the
// room is, and does not call the patch starved.
func TestLevelBudgetSaysWhereTheRoomIs(t *testing.T) {
	s := NewSpec()
	s.Amp = "CLEAN CLASSIC"
	s.AmpParams.Gain = 60
	s.AmpParams.Master = 70
	s.Compressor = true
	s.CompParams.Level = 90

	budget := LevelBudgetOf(s)
	if len(budget.Short) != 0 {
		t.Fatalf("short = %v, want nothing starved at drive 60", budget.Short)
	}
	if strings.Contains(budget.Note, "nothing left") {
		t.Fatalf("note = %q, want room named before the ceiling", budget.Note)
	}
	if !strings.Contains(budget.Note, "70") || !strings.Contains(budget.Note, "90") {
		t.Fatalf("note = %q, want the master and the compressor level it read", budget.Note)
	}
}

// An unfilled Spec has nothing to say: the report must not turn an unset -1
// into "the drive is -1, under noon".
func TestLevelBudgetSaysNothingAboutAnUnsetSpec(t *testing.T) {
	budget := LevelBudgetOf(NewSpec())
	if len(budget.Short) != 0 || len(budget.AtCeiling) != 0 {
		t.Fatalf("budget = %+v, want nothing claimed about an empty spec", budget)
	}
	if !strings.Contains(budget.Note, "nothing to report") {
		t.Fatalf("note = %q, want the empty spec named", budget.Note)
	}
}

// Everything at the wall: the honest answer is that the preset itself has
// nothing left to give.
func TestLevelBudgetAtTheCeiling(t *testing.T) {
	s := NewSpec()
	s.Amp = "BASS CLASSIC"
	s.AmpParams.Gain = 100
	s.AmpParams.Master = 100
	s.Compressor = true
	s.CompParams.Level = 100

	budget := LevelBudgetOf(s)
	if len(budget.AtCeiling) != 3 {
		t.Fatalf("at ceiling = %v, want all three knobs", budget.AtCeiling)
	}
	if !strings.Contains(budget.Note, "ceiling") {
		t.Fatalf("note = %q, want the ceiling named", budget.Note)
	}
}
