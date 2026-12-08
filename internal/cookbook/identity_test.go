package cookbook

import "testing"

// TestSameHardwareBeatsSameClass: two catalogs that class an amp differently must
// still agree on which block is that amp. The Mooer GE200 files its "800" under
// the manual's classic-rock group while the Gigboard tags the same Marshall JCM800
// as high gain, and scoring by tags alone handed back whichever block matched the
// source's class instead of the same amp.
func TestSameHardwareBeatsSameClass(t *testing.T) {
	source := []Ingredient{
		NewIngredient("ge200", KindAmp, "800", "Marshall JCM800", "crunch", "", ""),
	}
	target := []Ingredient{
		NewIngredient("gigboard", KindAmp, "Twin Clean", "Fender Twin", "clean", "", ""),
		NewIngredient("gigboard", KindAmp, "Plexi Crunch", "Marshall Plexi", "crunch", "", ""),
		NewIngredient("gigboard", KindAmp, "82 Lead 800 100W", "Marshall JCM800 2204", "highgain", "", ""),
	}

	plan, err := Map(source, target, "gigboard", []string{"800"})
	if err != nil {
		t.Fatalf("map: %v", err)
	}
	if target := plan.Matches[0].Target; target != "82 Lead 800 100W" {
		t.Fatalf("target = %q, want the block that names the same amp", target)
	}
}
