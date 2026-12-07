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
