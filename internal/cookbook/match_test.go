package cookbook

import "testing"

// TestAModelTheTargetHasIsKept: a cabinet the target catalog already names must
// not be scored away. Scoring by kind, tags and hardware alone handed back the
// first 4x12 of the catalog, so writing a Gigboard preset for the Gigboard
// turned 4x12 Green 20W into 4x12 65W.
func TestAModelTheTargetHasIsKept(t *testing.T) {
	source := []Ingredient{
		NewIngredient("gigboard", KindCab, "4x12 65W", "Celestion 65W", "4x12", "", ""),
		NewIngredient("gigboard", KindCab, "4x12 Green 20W", "Marshall", "4x12", "", ""),
	}
	target := source

	plan, err := Map(source, target, "gigboard", []string{"4x12 Green 20W"})
	if err != nil {
		t.Fatalf("map: %v", err)
	}
	if len(plan.Matches) != 1 || plan.Matches[0].Target != "4x12 Green 20W" {
		t.Fatalf("target = %+v, want the same cabinet back", plan.Matches)
	}
	if plan.Matches[0].Reason != "same model" {
		t.Fatalf("reason = %q, want it to say the model is the same", plan.Matches[0].Reason)
	}
}
