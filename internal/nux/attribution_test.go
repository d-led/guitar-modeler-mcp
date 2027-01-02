package nux

import "testing"

func TestTheAttributionTablesNameCatalogModels(t *testing.T) {
	// given the hand-written attribution tables (when each key is looked up in
	// the catalog), then every key is a model the catalog lists — a misspelt
	// key would be an attribution no model ever reads
	for _, table := range []map[string]string{modelListInspiredBy, supplementalInspiredBy} {
		for model, hardware := range table {
			if _, ok := EffectByName(model); !ok {
				t.Errorf("%q is not a catalog model (attributed to %q)", model, hardware)
			}
		}
	}
	for model, aliases := range modelAliases {
		if _, ok := EffectByName(model); !ok {
			t.Errorf("%q is not a catalog model (aliased %v)", model, aliases)
		}
	}
}

func TestAliasesAreACopyOfTheNamesTheModelGoesBy(t *testing.T) {
	// given a model the other catalogs know under another name (when its
	// aliases are read and then tampered with), then the answer is the names it
	// goes by and the table behind it is untouched
	match, ok := EffectByName("Match D30")
	if !ok {
		t.Fatal("Match D30 not in catalog")
	}
	got := Aliases(match)
	if len(got) != 1 || got[0] != "Matchless DC30" {
		t.Fatalf("Match D30 aliases = %v, want the Matchless DC30", got)
	}
	got[0] = "tampered"
	if again := Aliases(match); again[0] != "Matchless DC30" {
		t.Fatalf("the table changed through its answer: %v", again)
	}
}
