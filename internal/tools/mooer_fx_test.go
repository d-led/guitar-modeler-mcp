package tools

import (
	"encoding/json"
	"strings"
	"testing"
)

// fxLists asks the server for a Mooer device's effect modules and decodes the
// per-module lists the way a caller reads them.
func fxLists(t *testing.T, args map[string]any) map[string][]catalogItem {
	t.Helper()
	text := resultText(t, rpc(t, newIntegrationServer(t), 1, "tools/call", map[string]any{
		"name":      "mooer_catalog_list_fx",
		"arguments": args,
	}))
	var modules map[string][]catalogItem
	if err := json.Unmarshal([]byte(text), &modules); err != nil {
		t.Fatalf("decode fx lists %q: %v", text, err)
	}
	return modules
}

// Amps and cabs have their own tools, so the effect listing must not repeat
// them under a module key a caller could mistake for an effect block.
func TestMooerFXListsEveryEffectModuleButNotAmpOrCab(t *testing.T) {
	modules := fxLists(t, map[string]any{"model": "ge150pro"})

	for _, want := range []string{"fx", "od", "mod", "delay", "reverb"} {
		if len(modules[want]) == 0 {
			t.Errorf("no effects listed for module %q: %v", want, modules)
		}
	}
	for _, unwanted := range []string{"amp", "cab"} {
		if _, listed := modules[unwanted]; listed {
			t.Errorf("module %q is listed as an effect module", unwanted)
		}
	}
}

// The distortion module is called OD in the preset record and DS on the
// device's screen; an agent may use either name.
func TestMooerFXAcceptsDSAsTheNameOfTheDistortionModule(t *testing.T) {
	modules := fxLists(t, map[string]any{"model": "ge150pro", "module": "ds"})

	if len(modules) != 1 {
		t.Fatalf("module filter ds returned %d modules: %v", len(modules), modules)
	}
	if len(modules["od"]) == 0 {
		t.Fatalf("ds did not select the od module: %v", modules)
	}
}

func TestMooerFXFiltersOneModuleByName(t *testing.T) {
	modules := fxLists(t, map[string]any{"model": "ge150pro", "module": "delay", "query": "analog"})

	// The device spells its models in capitals, so the filter and the answer do not
	// agree on case.
	if len(modules["delay"]) != 1 || !strings.EqualFold(modules["delay"][0].Name, "Analog") {
		t.Fatalf("delay filtered by analog = %v, want the single Analog delay", modules["delay"])
	}
}
