package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A tone dialled for a NUX unit lands as the unit's own preset file and as its
// printable card, and the card carries the preset itself.
func TestIntegrationNuxDesignWritesThePresetAndItsCard(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "nux_design",
		"arguments": map[string]any{
			"name":       "Solo Test",
			"model":      "mighty40mk2",
			"amp":        "Tweedy",
			"amp_params": map[string]any{"Gain": 55},
			"fx":         []any{map[string]any{"type": "Rose Comp", "params": map[string]any{"Sustain": 35}}},
			"output_dir": dir,
		},
	}))

	presetPath := filepath.Join(dir, "Solo Test.nuxqr")
	cardPath := filepath.Join(dir, "Solo Test.nux.html")
	mustContain(t, out, presetPath, cardPath)
	if _, err := os.Stat(presetPath); err != nil {
		t.Fatalf("the preset file was not written: %v", err)
	}
	card, err := os.ReadFile(cardPath)
	if err != nil {
		t.Fatalf("the card was not written: %v", err)
	}
	if !strings.Contains(string(card), "<svg") || !strings.Contains(string(card), "Tweedy") {
		t.Error("the card carries neither the preset's QR code nor the amp it runs")
	}
}

// The catalog tools name the models a design call takes, with the hardware
// they stand for.
func TestIntegrationNuxCatalogListsTheUnitsModels(t *testing.T) {
	s := newIntegrationServer(t)

	amps := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "nux_catalog_list_amps",
		"arguments": map[string]any{"model": "mighty40mk2", "query": "vivo"},
	}))
	mustContain(t, amps, "Vivo")

	fx := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "nux_catalog_list_fx",
		"arguments": map[string]any{"query": "reverb"},
	}))
	if !strings.Contains(fx, "delay") && !strings.Contains(fx, "reverb") {
		t.Errorf("the effect list holds no echo or reverb block: %s", fx)
	}
}

// A preset handed over from someone else gets a card too, whatever unit wrote
// it.
func TestIntegrationNuxSetupCardReadsAPresetFile(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()
	resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "nux_design",
		"arguments": map[string]any{
			"name": "From A Friend", "model": "mightyplugpro", "amp": "Tweedy", "output_dir": dir,
		},
	}))

	out := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name": "nux_setup_card",
		"arguments": map[string]any{
			"preset_file": filepath.Join(dir, "From A Friend.mppropatch"),
			"model":       "mightyplugpro",
		},
	}))
	mustContain(t, out, "From A Friend.nux.html")
}
