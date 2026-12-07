package cookbook

import "testing"

func TestCabClassReadsWhatTheCatalogStates(t *testing.T) {
	for _, tc := range []struct{ name, ref, want string }{
		{"SUP ZEP", `Supro® 1x6" cabinet with oval speaker`, "1x6"},
		{"1x12 Tweed Lux", "Fender Tweed Deluxe", "1x12"},
		{"British 4x12", "", "4x12"},
		{"8x10 Blue Line", "Ampeg SVT", "8x10"},
		{"J-120", "Roland JC-120 Jazz Chorus", ""},
		{"CITRUS 412", "Orange PPC412", "4x12"},
		{"US DLX 112", "", "1x12"},
		{"1960 412", "Marshall 1960A 4x12", "4x12"},
		{"MKBASS212", "", ""},
		{"REGAL TONE 110", "Tone King Falcon 1x10", "1x10"},
		{"BogSV", "Bogner® Shiva 1x12\" cabinet", "1x12"},
	} {
		if got := CabClass(tc.name, tc.ref); got != tc.want {
			t.Errorf("CabClass(%q, %q) = %q, want %q", tc.name, tc.ref, got, tc.want)
		}
	}
}

// TestAnAmpNameStatesItsGain: the THR catalog carries no gain field, but its
// models are named CLEAN, CRUNCH, LEAD and HI GAIN. That word is the device's
// own, so it tags the ingredient; a name that says nothing stays untagged.
func TestAnAmpNameStatesItsGain(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"CLEAN CLASSIC", "clean"},
		{"CRUNCH BOUTIQUE", "crunch"},
		{"LEAD MODERN", "crunch"},
		{"HI GAIN CLASSIC", "highgain"},
		{"Boutique 2x12", ""},
	} {
		tags := NewIngredient("thr", KindAmp, tc.name, "", KindAmp, "", "").Tags
		if tc.want == "" {
			for _, tag := range tags {
				if tag == "clean" || tag == "crunch" || tag == "highgain" || tag == "edge" {
					t.Errorf("%q carries gain tag %q, want none", tc.name, tag)
				}
			}
			continue
		}
		if !containsString(tags, tc.want) {
			t.Errorf("%q tags = %v, want %q", tc.name, tags, tc.want)
		}
	}
}

// containsString reports whether a slice holds a value.
func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
