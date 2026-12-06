package plan

import (
	"errors"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

func TestApplyReportsEveryEntryThatDoesNotTravel(t *testing.T) {
	// given a plan with an unmatched block, a block the preset has not got, and
	// one the target refuses
	report := Report{Entries: []Entry{
		{Block: "Unknown Amp", Role: "amp", Reason: "unknown source block"},
		{Block: "Ghost", Role: "fx", Matched: true, Target: "Some FX"},
		{Block: "Full Amp", Role: "amp", Matched: true, Target: "Amp"},
	}}
	blocks := map[string]xchange.Block{"Full Amp": {Model: "Full Amp"}}

	// when they are applied
	lost := Apply(report, blocks, func(entry Entry, _ xchange.Block) error {
		return errors.New("the amp block is taken")
	})

	// then each one is a line, in the plan's order
	want := []string{
		"Unknown Amp: unknown source block",
		"Ghost: not in the neutral preset",
		"Full Amp: the amp block is taken",
	}
	if err := equalLines(lost, want); err != "" {
		t.Fatal(err)
	}
}

func TestApplyPlacesTheEntriesThatTravel(t *testing.T) {
	// given a matched entry the preset carries
	report := Report{Entries: []Entry{{Block: "Amp", Role: "amp", Matched: true, Target: "Amp"}}}
	blocks := map[string]xchange.Block{"Amp": {Model: "Amp"}}
	placed := 0

	// when it is applied
	lost := Apply(report, blocks, func(Entry, xchange.Block) error {
		placed++
		return nil
	})

	// then it is placed and nothing is reported lost
	if placed != 1 || len(lost) != 0 {
		t.Fatalf("placed %d, lost %v; want one placement and no loss", placed, lost)
	}
}

// equalLines returns why two line lists differ, "" when they agree.
func equalLines(got, want []string) string {
	if len(got) != len(want) {
		return "got " + strings.Join(got, " | ") + ", want " + strings.Join(want, " | ")
	}
	for i := range want {
		if got[i] != want[i] {
			return "line " + got[i] + ", want " + want[i]
		}
	}
	return ""
}
