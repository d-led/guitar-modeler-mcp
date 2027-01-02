package cookbook

import "testing"

func TestMatchHarmonizerPrefersPitchThenFallsBackToDelayWithPitch(t *testing.T) {
	// given a harmonizer to place and three possible target effects
	harm := NewIngredient("src", KindFX, "Harmony", "", "pitch", "", "harmonizer")
	plainDelay := NewIngredient("tgt", KindFX, "Digital Delay", "", "delay", "", "digital delay")
	pitch := NewIngredient("tgt", KindFX, "Pitch Shifter", "", "pitch", "", "pitch shifter")
	delayWithPitch := NewIngredient("tgt", KindFX, "Pitch Echo", "", "", "", "delay with harmonizer")

	// then a real pitch shifter wins over the delay that also pitch-shifts
	best, _, ok := bestMatch(harm, []Ingredient{plainDelay, pitch, delayWithPitch})
	if !ok || best.Name != "Pitch Shifter" {
		t.Fatalf("best = %q, want Pitch Shifter", best.Name)
	}

	// and without one, the delay that pitch-shifts still covers it
	best, _, ok = bestMatch(harm, []Ingredient{plainDelay, delayWithPitch})
	if !ok || best.Name != "Pitch Echo" {
		t.Fatalf("best = %q, want Pitch Echo", best.Name)
	}

	// while a plain delay cannot
	if _, _, ok := bestMatch(harm, []Ingredient{plainDelay}); ok {
		t.Fatal("a plain delay matched a harmonizer; it should refuse")
	}
}

func TestCanonicalParam(t *testing.T) {
	cases := map[string]string{
		"GAIN":       "gain",
		"DRIVE":      "gain",
		"OVERDRIVE":  "gain",
		"GainA":      "gain",
		"TONE":       "tone",
		"DIRECT MIX": "mix",
		"Pre-Delay":  "predelay", // the hyphen is a spelling, not a different knob
		"PreDelay":   "predelay",
		"FLUTTER":    "flutter", // unknown falls back to itself
	}
	for raw, want := range cases {
		if got := canonicalParam(raw); got != want {
			t.Errorf("canonicalParam(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestLinkParams(t *testing.T) {
	src := Ingredient{Params: []string{"GAIN", "TONE", "FLUTTER"}}
	tgt := Ingredient{Params: []string{"DRIVE", "TREBLE", "FLUTTER"}}

	links := linkParams(src, tgt)
	got := map[string]ParamLink{}
	for _, l := range links {
		got[l.Canonical] = l
	}
	if l, ok := got["gain"]; !ok || l.Source != "GAIN" || l.Target != "DRIVE" {
		t.Fatalf("gain link = %+v, want GAIN -> DRIVE", l)
	}
	if l, ok := got["flutter"]; !ok || l.Target != "FLUTTER" {
		t.Fatalf("flutter link = %+v, want FLUTTER -> FLUTTER", l)
	}
	if _, ok := got["tone"]; ok {
		t.Fatal("TONE must not link to TREBLE")
	}
}

// An amp's output level is Master on some devices and Volume on others.
func TestAnAmpsMasterLinksToTheTargetAmpsVolume(t *testing.T) {
	src := Ingredient{Kind: "amp", Params: []string{"GainA", "Master"}}
	tgt := Ingredient{Kind: "amp", Params: []string{"Gain", "Volume"}}

	links := linkParams(src, tgt)
	for _, l := range links {
		if l.Canonical == "master" {
			if l.Source != "Master" || l.Target != "Volume" {
				t.Fatalf("master link = %+v, want Master -> Volume", l)
			}
			return
		}
	}
	t.Fatalf("no master link in %+v", links)
}

// A pedal's Volume is its output level, which is not an amp's master volume.
func TestAPedalsVolumeDoesNotBecomeAnAmpsMaster(t *testing.T) {
	src := Ingredient{Kind: "amp", Params: []string{"Master"}}
	tgt := Ingredient{Kind: "fx", Params: []string{"Volume"}}

	if links := linkParams(src, tgt); len(links) != 0 {
		t.Fatalf("an amp master linked into a pedal: %+v", links)
	}
}

// The amp decides the cabinet when a catalog names a cabinet only by its speaker
// count: "American 2x12" against a catalog of 2x12s shares the count with every
// one of them, so the amp modeled after a Fender must take the cabinet modeled
// after a Fender rather than whichever 2x12 comes first.
func TestACabinetThatSharesNoMakeWithItsMatchFollowsItsAmp(t *testing.T) {
	source := []Ingredient{
		NewIngredient("thr", KindAmp, "CLEAN CLASSIC", "Fender Twin Reverb / Deluxe Reverb", "clean", "clean", ""),
		NewIngredient("thr", KindCab, "American 2x12", "", "", "", "American-style 2x12"),
	}
	target := []Ingredient{
		NewIngredient("gigboard", KindAmp, "67 Black Duo", "Fender 67 Blackface Deluxe", "clean", "clean", ""),
		NewIngredient("gigboard", KindCab, "2x12 AC Blue", "Vox 66 AC30", "", "", "Vox AC30 style 2x12"),
		NewIngredient("gigboard", KindCab, "2x12 Black Panel Duo", "Fender 67 Blackface Twin Reverb", "", "", "Fender Twin style 2x12"),
	}

	plan, err := Map(source, target, "gigboard", []string{"CLEAN CLASSIC", "American 2x12"})
	if err != nil {
		t.Fatalf("Map: %v", err)
	}
	if cab := targetOf(t, plan, "American 2x12"); cab != "2x12 Black Panel Duo" {
		t.Fatalf("cab = %q, want the Fender cabinet the amp implies", cab)
	}
}

// A cabinet that names its own make keeps the match it found: the amp does not
// override a speaker the source already named.
func TestACabinetThatNamesItsMakeKeepsItsMatch(t *testing.T) {
	source := []Ingredient{
		NewIngredient("thr", KindAmp, "CLEAN CLASSIC", "Fender Twin Reverb / Deluxe Reverb", "clean", "clean", ""),
		NewIngredient("thr", KindCab, "Marshall 4x12", "", "", "", "Marshall-style 4x12"),
	}
	target := []Ingredient{
		NewIngredient("gigboard", KindAmp, "67 Black Duo", "Fender 67 Blackface Deluxe", "clean", "clean", ""),
		NewIngredient("gigboard", KindCab, "4x12 65W", "Marshall", "", "", "Marshall style 4x12"),
		NewIngredient("gigboard", KindCab, "4x12 Black Panel", "Fender 67 Blackface Twin Reverb", "", "", "Fender Twin style 4x12"),
	}

	plan, err := Map(source, target, "gigboard", []string{"CLEAN CLASSIC", "Marshall 4x12"})
	if err != nil {
		t.Fatalf("Map: %v", err)
	}
	if cab := targetOf(t, plan, "Marshall 4x12"); cab != "4x12 65W" {
		t.Fatalf("cab = %q, want the Marshall cabinet the source named", cab)
	}
}

// targetOf is a planned block's target model.
func targetOf(t *testing.T, plan Plan, source string) string {
	t.Helper()
	for _, m := range plan.Matches {
		if m.Source == source {
			return m.Target
		}
	}
	t.Fatalf("no match recorded for %q in %+v", source, plan.Matches)
	return ""
}
