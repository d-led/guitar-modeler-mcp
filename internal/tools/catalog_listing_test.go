package tools

import (
	"encoding/json"
	"testing"
)

// listing decodes a catalog listing response into the module names it carries.
func listing(t *testing.T, text string) []string {
	t.Helper()
	var items []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte(text), &items); err != nil {
		t.Fatalf("decode listing %q: %v", text, err)
	}
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.Name)
	}
	return names
}

// An agent picks effects by asking for them; without a query it needs the whole
// list, and with one it needs only the matches.
func TestCatalogListFXFiltersByQuery(t *testing.T) {
	s := newIntegrationServer(t)

	all := listing(t, resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "catalog_list_fx",
		"arguments": map[string]any{},
	})))
	if len(all) < 10 {
		t.Fatalf("unfiltered catalog_list_fx returned %d modules: %v", len(all), all)
	}

	matched := listing(t, resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "catalog_list_fx",
		"arguments": map[string]any{"query": "tape echo"},
	})))
	if len(matched) == 0 || matched[0] != "Tape Echo" {
		t.Fatalf("catalog_list_fx(query tape echo) = %v, want Tape Echo first", matched)
	}
}

// The category listing is how a caller narrows a long list, so the category it
// names has to exist and its members have to be that category's effects.
func TestCatalogListsEffectsByCategory(t *testing.T) {
	s := newIntegrationServer(t)

	categories := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "catalog_list_fx_categories",
		"arguments": map[string]any{},
	}))
	mustContain(t, categories, "delay", "reverb")

	delays := listing(t, resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "catalog_list_fx_by_category",
		"arguments": map[string]any{"category": "delay"},
	})))
	if len(delays) == 0 {
		t.Fatal("catalog_list_fx_by_category(delay) listed nothing")
	}
	for _, name := range delays {
		if name == "Chorus" {
			t.Fatalf("the delay category lists Chorus: %v", delays)
		}
	}
}
