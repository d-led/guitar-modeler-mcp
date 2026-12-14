package thr

import (
	"strings"
	"testing"

	device "github.com/d-led/guitar-modeler-mcp/internal/thr"
)

// TestDecodedAmpCarriesTheHardwareItStandsFor: the amp's catalog entry says which
// amplifier it models, and that text is the only thing a mapping to another
// device can pair it on. Without it a decoded LEAD MODERN reached the Gigboard as
// "99 PV51 II Clean": the name alone says nothing about a 5150.
func TestDecodedAmpCarriesTheHardwareItStandsFor(t *testing.T) {
	d := device.Default()
	cell, ok := d.Cell("LEAD MODERN")
	if !ok {
		t.Fatalf("the THR catalog has no LEAD MODERN: %v", cell)
	}
	spec := device.NewSpec()
	spec.Name = "Brown"
	spec.Amp = cell.Name

	preset, err := Decode(spec)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	amp := blockNamed(t, preset, cell.Name)
	if amp.BasedOn != cell.InspiredBy {
		t.Errorf("based on = %q, want the catalog's %q", amp.BasedOn, cell.InspiredBy)
	}
	if !strings.Contains(strings.ToLower(amp.BasedOn), "5150") {
		t.Errorf("based on = %q, want the 5150 the model stands for", amp.BasedOn)
	}
}
