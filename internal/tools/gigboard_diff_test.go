package tools

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
)

// designRig dials one tone with the design tool and returns the .rig it wrote.
func designRig(t *testing.T, s *mcp.Server, id int, args map[string]any) string {
	t.Helper()
	dir, ok := args["output_dir"].(string)
	if !ok {
		t.Fatalf("designRig needs an output_dir in %v", args)
	}
	resultText(t, rpc(t, s, id, "tools/call", map[string]any{"name": "design_rig", "arguments": args}))
	return singleGlob(t, filepath.Join(dir, "*.rig"))[0]
}

// Comparing two rigs is how a caller sees what one tone has that another does
// not, so identical rigs have to report no differences at all.
func TestDiffRigsReportsTheFieldsThatDiffer(t *testing.T) {
	s := newIntegrationServer(t)
	first := designRig(t, s, 1, map[string]any{
		"name": "Diff A", "amp": "Marshall JCM800", "output_dir": t.TempDir(),
	})
	second := designRig(t, s, 2, map[string]any{
		"name": "Diff B", "amp": "Fender Twin Reverb", "output_dir": t.TempDir(),
	})

	diff := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name":      "rig_diff",
		"arguments": map[string]any{"rig_file_a": first, "rig_file_b": second},
	}))
	mustContain(t, diff, "data.Patch.children.Amp.children.Type.string", "82 Lead 800 50W", "67 Black Duo")

	same := resultText(t, rpc(t, s, 4, "tools/call", map[string]any{
		"name":      "rig_diff",
		"arguments": map[string]any{"rig_file_a": first, "rig_file_b": first},
	}))
	if same != "[]" {
		t.Fatalf("diff of a rig with itself = %s, want no differences", same)
	}
}

func TestDiffRigsNeedsBothRigs(t *testing.T) {
	resp := rpc(t, newIntegrationServer(t), 1, "tools/call", map[string]any{
		"name":      "rig_diff",
		"arguments": map[string]any{"rig_file_a": "only-one.rig"},
	})
	result := resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("expected isError when rig_file_b is missing, got: %v", resp)
	}
	mustContain(t, resultText(t, resp), "rig_file_a and rig_file_b are required")
}

// A .mo received from someone else can be turned into the same printable card
// the design tool writes.
func TestRenderSetupCardDrawsTheCardForAnExistingMOFile(t *testing.T) {
	s := newIntegrationServer(t)
	presetDir := t.TempDir()
	resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "mooer_design",
		"arguments": map[string]any{
			"model": "ge200", "name": "Card Source", "amp": "Marshall JCM800",
			"output_dir": presetDir,
		},
	}))
	preset := singleGlob(t, filepath.Join(presetDir, "*.mo"))[0]

	cardDir := t.TempDir()
	out := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name": "render_setup_card",
		"arguments": map[string]any{
			"model": "ge200", "preset_file": preset, "output_dir": cardDir, "note": "Received preset",
		},
	}))

	card := singleGlob(t, filepath.Join(cardDir, "*.html"))[0]
	mustContain(t, out, card)
	body, err := os.ReadFile(card)
	if err != nil {
		t.Fatalf("read setup card: %v", err)
	}
	mustContain(t, string(body), "Card Source")
}

// Without a preset the tool has nothing to draw, and it must say so instead of
// writing a card named after the current directory.
func TestRenderSetupCardNeedsAPresetFile(t *testing.T) {
	resp := rpc(t, newIntegrationServer(t), 1, "tools/call", map[string]any{
		"name":      "render_setup_card",
		"arguments": map[string]any{"model": "ge200"},
	})
	result := resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("expected isError without a preset_file, got: %v", resp)
	}
	mustContain(t, resultText(t, resp), "preset_file is required")
}
