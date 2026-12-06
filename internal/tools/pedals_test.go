package tools

import (
	"path/filepath"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
)

// An expression-pedal assignment is a physical-control decision, so it has to
// survive the argument parser and land in the rig the device reads — and junk
// entries alongside a real one must not become pedals of their own.
func TestDesignRigAssignsTheNamedPedalsOnly(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "design_rig",
		"arguments": map[string]any{
			"name":       "Wah Rig",
			"amp":        "65 Black SR",
			"fx":         []any{map[string]any{"type": "Black Wah", "enabled": false}},
			"output_dir": dir,
			"pedals": []any{
				map[string]any{"module": "Black Wah", "param": "Pedal", "min": 10.0, "max": 90.0},
				map[string]any{"module": "Black Wah"}, // no param
				map[string]any{"param": "Pedal"},      // no module
				"not an object",                       // not a pedal at all
			},
		},
	}))

	path := singleGlob(t, filepath.Join(dir, "*.rig"))[0]
	file, err := readRigFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	hardware, err := rig.HardwareAssignments(file)
	if err != nil {
		t.Fatalf("HardwareAssignments: %v", err)
	}

	assigned := 0
	for _, pedal := range hardware.Pedals {
		for _, target := range pedal.Targets {
			assigned++
			if target.Module != "Black Wah" {
				t.Fatalf("pedal %s targets %q, want Black Wah", pedal.Name, target.Module)
			}
			if target.Min != 10 || target.Max != 90 {
				t.Fatalf("pedal %s range = %g..%g, want 10..90", pedal.Name, target.Min, target.Max)
			}
		}
	}
	if assigned != 1 {
		t.Fatalf("the rig carries %d pedal assignments, want the one named pedal", assigned)
	}
}
