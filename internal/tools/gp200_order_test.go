package tools

import (
	"testing"
)

// The playback order is a permutation of the eleven routing slots, so a list
// that repeats a block, leaves one out or names the FX loop cannot be written
// into routing at all — the caller has to hear that, not get a preset whose
// chain silently differs from the one they asked for.
func TestGP200DesignRefusesAnOrderThatIsNotAPermutation(t *testing.T) {
	for _, tc := range []struct {
		name  string
		order []any
		want  string
	}{
		{
			name:  "a block named twice",
			order: []any{"pre", "pre", "dst", "amp", "nr", "cab", "eq", "mod", "dly", "rvb", "vol"},
			want:  "listed twice",
		},
		{
			name:  "a short list",
			order: []any{"pre", "wah"},
			want:  "must list all 11 blocks",
		},
		{
			name:  "the FX loop",
			order: []any{"pre", "wah", "dst", "amp", "nr", "cab", "eq", "mod", "dly", "rvb", "fx_loop"},
			want:  "the FX loop is not one of the 11 chain blocks",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := rpc(t, newIntegrationServer(t), 1, "tools/call", map[string]any{
				"name": "gp200_design",
				"arguments": map[string]any{
					"name":       "Order Check",
					"amp":        "UK 800",
					"order":      tc.order,
					"output_dir": t.TempDir(),
				},
			})
			result := resp["result"].(map[string]any)
			if isErr, _ := result["isError"].(bool); !isErr {
				t.Fatalf("expected isError, got: %v", resp)
			}
			mustContain(t, resultText(t, resp), tc.want)
		})
	}
}
