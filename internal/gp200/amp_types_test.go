package gp200

import "testing"

// TestTheAmpTableHoldsTheManualTotals: the table is a transcription, so the
// manual's own count is what keeps it honest - 64 guitar amps, 5 bass amps and 2
// acoustic preamps. A model gaining or losing a category means the table and the
// manual have parted ways.
func TestTheAmpTableHoldsTheManualTotals(t *testing.T) {
	counts := map[string]int{}
	for _, category := range ampTypes {
		counts[category]++
	}

	known := map[string]bool{"Clean": true, "Drive": true, "Hi Gain": true, "Bass": true, "Acoustic": true}
	for name, category := range ampTypes {
		if !known[category] {
			t.Errorf("%s carries %q, which is not one of the manual's categories", name, category)
		}
	}
	guitar := counts["Clean"] + counts["Drive"] + counts["Hi Gain"]
	if guitar != 64 || counts["Bass"] != 5 || counts["Acoustic"] != 2 {
		t.Fatalf("the manual lists 64 guitar, 5 bass and 2 acoustic amps, the table holds %d, %d and %d",
			guitar, counts["Bass"], counts["Acoustic"])
	}
}

// TestEveryAmpIsCategorizedButANAMSlot: the AMP module lists 71 catalogued
// models and five NAM slots, which hold whatever the player imports and so have
// no category of their own.
func TestEveryAmpIsCategorizedButANAMSlot(t *testing.T) {
	for _, amp := range Amps() {
		if _, ok := AmpType(amp.Name); ok || amp.Name == "SnapTone" {
			continue
		}
		t.Errorf("%s is in the catalog but the table does not categorize it", amp.Name)
	}
	if _, ok := AmpType("SnapTone"); ok {
		t.Error("a NAM slot has no category")
	}
}
