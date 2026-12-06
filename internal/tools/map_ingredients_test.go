package tools

import (
	"encoding/json"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
)

// portingDevices is every device the block-level porting accepts, in the names
// device_list reports.
var portingDevices = []string{
	"gigboard", "quad-cortex", "wazaair", "ge200", "ge150", "ge150pro", "ge100pro",
	"thr", "thr10", "thr10x", "gp200", "gp200lt",
}

// mapOneBlock ports one block of a device and returns the reported coverage.
func mapOneBlock(t *testing.T, source, target, block string) (float64, string) {
	t.Helper()
	out := resultText(t, rpc(t, newIntegrationServer(t), 1, "tools/call", map[string]any{
		"name": "map_ingredients",
		"arguments": map[string]any{
			"source_device": source,
			"target_device": target,
			"blocks":        []any{block},
		},
	}))
	var plan struct {
		Matches  []map[string]any `json:"matches"`
		Coverage float64          `json:"coverage"`
	}
	if err := json.Unmarshal([]byte(out), &plan); err != nil {
		t.Fatalf("map_ingredients(%s -> %s) output not JSON: %s", source, target, out)
	}
	if len(plan.Matches) != 1 {
		t.Fatalf("map_ingredients(%s -> %s) listed %d matches, want the one block:\n%s",
			source, target, len(plan.Matches), out)
	}
	return plan.Coverage, out
}

// ampOf returns a named amp of a device, so the ported block is one the device
// really has.
func ampOf(t *testing.T, device string) string {
	t.Helper()
	list, err := ingredients.Lookup(device)
	if err != nil {
		t.Fatalf("Lookup(%q): %v", device, err)
	}
	for _, in := range list {
		if in.Kind == cookbook.KindAmp {
			return in.Name
		}
	}
	t.Fatalf("%s lists no amp", device)
	return ""
}

// Block-level porting is the other half of cross-device mapping, so every
// device has to work on both sides of it: its own amp has to leave, and a
// Gigboard amp has to land on it.
func TestMapIngredientsTakesEveryDeviceOnBothSides(t *testing.T) {
	const gigboardAmp = "82 Lead 800 100W"

	for _, device := range portingDevices {
		if device == "gigboard" {
			continue
		}
		t.Run(device+"-as-source", func(t *testing.T) {
			coverage, out := mapOneBlock(t, device, "gigboard", ampOf(t, device))
			if coverage == 0 {
				t.Fatalf("the amp did not port from %s to gigboard:\n%s", device, out)
			}
		})
		t.Run(device+"-as-target", func(t *testing.T) {
			coverage, out := mapOneBlock(t, "gigboard", device, gigboardAmp)
			if coverage == 0 {
				t.Fatalf("a Gigboard amp did not port to %s:\n%s", device, out)
			}
		})
	}
}
