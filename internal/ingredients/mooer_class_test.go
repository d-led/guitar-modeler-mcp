package ingredients

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
)

// TestAGP150ProAmpBorrowsTheClassAMooerManualStates: the GE150 Pro's names state
// the hardware ("Brit 800", "Dual Rect") but not the gain, and another Mooer
// model's manual classes the same amp. Without the borrow every amp of the
// default Mooer target is unclassed, so a request by gain cannot find one.
//
// A hardware both channels of which are classed stays unread: "Dual Rect" fits
// the clean row and the lead row equally well, and the catalog does not say which
// channel it models, so it keeps no class rather than the first row's.
func TestAGP150ProAmpBorrowsTheClassAMooerManualStates(t *testing.T) {
	want := map[string]string{
		"Brit 800":  "crunch", // the GE200's "800", from the manual's classic-rock group
		"Dual Rect": "",
	}
	items, err := Lookup("ge150pro")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	found := map[string]bool{}
	for _, item := range items {
		class, wanted := want[item.Name]
		if !wanted || item.Kind != cookbook.KindAmp {
			continue
		}
		found[item.Name] = true
		if gain := cookbook.GainOf(item.Tags); gain != class {
			t.Errorf("%s carries gain %q, want %q", item.Name, gain, class)
		}
	}
	for name := range want {
		if !found[name] {
			t.Errorf("the GE150 Pro catalog has no %s", name)
		}
	}
}
