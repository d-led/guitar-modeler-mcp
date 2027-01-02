package cookbook

import (
	"strings"
	"testing"
)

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

// TestACabGoesToItsOwnSpeakerConfiguration: a cabinet is its speakers. A source
// 1x12 must reach the target's 1x12 rather than a 4x10 whose name happens to share
// a word, and a source 1x8 - which the target has none of - must reach the one
// that keeps the count, not the biggest box in the catalogue.
func TestACabGoesToItsOwnSpeakerConfiguration(t *testing.T) {
	target := []Ingredient{
		NewIngredient("mooer", KindCab, "US BASS 410", "Fender Bassman 4x10", KindCab, "", ""),
		NewIngredient("mooer", KindCab, "US DLX 112", "Fender Deluxe Reverb 1x12", KindCab, "", ""),
		NewIngredient("mooer", KindCab, "UK 412", "Marshall 1960 4x12", KindCab, "", ""),
	}

	for _, tc := range []struct{ source, want string }{
		{"1x12 Black Panel Lux", "US DLX 112"},
		{"1x8 Custom", "US DLX 112"},
	} {
		src := []Ingredient{NewIngredient("gigboard", KindCab, tc.source, "Fender Champ", KindCab, "", "")}
		plan, err := Map(src, target, "ge150pro", []string{tc.source})
		if err != nil {
			t.Fatalf("map %s: %v", tc.source, err)
		}
		if got := plan.Matches[0].Target; got != tc.want {
			t.Fatalf("%s -> %s, want %s", tc.source, got, tc.want)
		}
	}
}

// TestACabThatChangesItsSpeakersSaysSo: a tone played through a 1x8 and one played
// through a 1x12 are not the same tone, so the plan says the configuration moved
// instead of only naming the model it moved to.
func TestACabThatChangesItsSpeakersSaysSo(t *testing.T) {
	source := []Ingredient{NewIngredient("gigboard", KindCab, "1x8 Custom", "Fender Champ", KindCab, "", "")}
	target := []Ingredient{NewIngredient("mooer", KindCab, "US DLX 112", "Fender Deluxe Reverb 1x12", KindCab, "", "")}

	plan, err := Map(source, target, "ge150pro", []string{"1x8 Custom"})
	if err != nil {
		t.Fatalf("map: %v", err)
	}
	if note := plan.Matches[0].Note; note == "" || !contains(note, "1x8") || !contains(note, "1x12") {
		t.Fatalf("note = %q, want both configurations named", note)
	}
}

// TestACabThatKeepsItsSpeakersIsQuiet: nothing changed, so there is nothing to say.
func TestACabThatKeepsItsSpeakersIsQuiet(t *testing.T) {
	source := []Ingredient{NewIngredient("gigboard", KindCab, "4x12 Green 20W", "Marshall", KindCab, "", "")}
	target := []Ingredient{NewIngredient("mooer", KindCab, "UK 412", "Marshall 1960 4x12", KindCab, "", "")}

	plan, err := Map(source, target, "ge150pro", []string{"4x12 Green 20W"})
	if err != nil {
		t.Fatalf("map: %v", err)
	}
	if note := plan.Matches[0].Note; note != "" {
		t.Fatalf("note = %q, want silence when the speakers did not move", note)
	}
}

func contains(text, want string) bool { return strings.Contains(text, want) }

// TestAnAliasIsAnotherNameForTheSameHardware: a model the target knows under
// another name — the designation the vendor writes differently — lands on that
// model through the alias, gain class and all.
func TestAnAliasIsAnotherNameForTheSameHardware(t *testing.T) {
	src := NewIngredient("nux", KindAmp, "Match D30", "Matchless C-30", KindAmp, "crunch", "Match D30 Guitar amp")
	src.Aliases = []string{"Matchless DC30"}
	target := []Ingredient{
		NewIngredient("gigboard", KindAmp, "93 MS30", "Matchless DC30", KindAmp, "clean", "Matchless DC30"),
		NewIngredient("gigboard", KindAmp, "11 EPB II Crunch", "Engl Powerball II", KindAmp, "crunch", "Engl Powerball II"),
	}

	plan, err := Map([]Ingredient{src}, target, "gigboard", []string{src.Name})
	if err != nil {
		t.Fatalf("map: %v", err)
	}
	if got := plan.Matches[0].Target; got != "93 MS30" {
		t.Fatalf("Match D30 -> %q, want 93 MS30 (the Matchless DC30)", got)
	}
}

// TestANameIsReadWithoutItsCaseOrSpacing: a person types a model name the way
// it is said — the same words, in any case and with whatever separators — and
// the name still names the model.
func TestANameIsReadWithoutItsCaseOrSpacing(t *testing.T) {
	amp := NewIngredient("nux", KindAmp, "Plexi 45", "Marshall JTM 45 2245", KindAmp, "crunch", "")
	amp.Aliases = []string{"Marshall JTM45"}

	for _, asked := range []string{"Plexi 45", "PLEXI-45", "plexi45", "marshall jtm45", "Marshall JTM-45"} {
		if !amp.Named(asked) {
			t.Errorf("%q names the amp, want it read as Plexi 45", asked)
		}
	}
	for _, asked := range []string{"Plexi 100", "", "Marshall JCM800"} {
		if amp.Named(asked) {
			t.Errorf("%q is another model, want it refused", asked)
		}
	}
}

// TestAMakeAloneIsNotTheSameHardware: two catalogs that both wrote only a make
// share no hardware, so a reference that reads the same but names no model is
// no hardware match.
func TestAMakeAloneIsNotTheSameHardware(t *testing.T) {
	src := NewIngredient("gigboard", KindAmp, "59 Tweed Prince", "Fender", KindAmp, "edge", "")
	target := []Ingredient{NewIngredient("mooer", KindAmp, "US BLUES CL", "Fender", KindAmp, "clean", "")}

	if got, ok := sameReferenceModel(src, target); ok {
		t.Fatalf("a reference that is only a make matched %q, want no hardware match", got.Name)
	}
}
