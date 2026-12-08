package cookbook

import "testing"

// TestAKeywordMatchesWhereAWordStarts: the dictionary matches word prefixes, so
// "Distortion" is a drive and "Octaver" an octave, but "hall" inside "Marshall"
// is not a reverb. Measured on the GP-200's UK 800, whose reference is a
// Marshall and which came back tagged as a reverb.
func TestAKeywordMatchesWhereAWordStarts(t *testing.T) {
	for _, tc := range []struct {
		text    string
		want    string
		mustNot string
	}{
		{text: "Marshall® JCM800", mustNot: "hall"},
		{text: "Marshall Super Lead", mustNot: "hall"},
		{text: "Plate hall reverb", want: "hall"},
		{text: "Distortion", want: "drive"},
		{text: "Octaver", want: "octave"},
	} {
		tags := tagsFor(tc.text)
		if tc.want != "" && !hasTagIn(tags, tc.want) {
			t.Errorf("%q did not get the tag %q (got %v)", tc.text, tc.want, tags)
		}
		if tc.mustNot != "" && hasTagIn(tags, tc.mustNot) {
			t.Errorf("%q got the tag %q (got %v)", tc.text, tc.mustNot, tags)
		}
	}
}

// TestAGainClassIsSpelledEitherWay: a caller that measured the class says
// "highgain" while the catalog table keys "high gain"; both mean the same amp.
func TestAGainClassIsSpelledEitherWay(t *testing.T) {
	for _, written := range []string{"highgain", "high gain", "high-gain"} {
		in := NewIngredient("test", KindAmp, "UK 800", "Marshall JCM800", KindAmp, written, "")
		if GainOf(in.Tags) != "highgain" {
			t.Errorf("gain %q produced tags %v, want highgain", written, in.Tags)
		}
	}
}

// hasTagIn reports whether a tag list holds a tag.
func hasTagIn(tags []string, want string) bool {
	for _, tag := range tags {
		if tag == want {
			return true
		}
	}
	return false
}
