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
}
