package ingredients

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
)

// TestAGP200BassAmpCarriesTheBassAmpKind: the GP-200's catalog has no field that
// says guitar or bass, so a bass recipe used to be refused for that device
// ("has no bassamp block"). The manual's own Type column says it for five models.
//
// Foxy 15TB is not one of them: the manual's text for it repeats the VOX AC-100
// bass amp's paragraph, its Type column says Clean, and the model is a 15-watt
// guitar combo.
func TestAGP200BassAmpCarriesTheBassAmpKind(t *testing.T) {
	for _, name := range []string{"Classic Bass", "Mini Bass", "Bass Pre", "Foxy Bass"} {
		if kind := gp200KindNamed(t, name); kind != cookbook.KindBassAmp {
			t.Errorf("%s kind = %q, want %q", name, kind, cookbook.KindBassAmp)
		}
	}
}

// TestABassmanIsNotABassAmp: the word has to match whole. A '59 Bassman stands
// for a guitar amp, and a bass preset drafted onto it would be the wrong amp.
func TestABassmanIsNotABassAmp(t *testing.T) {
	for _, name := range []string{"Bellman 59N", "Bellman 59B"} {
		if kind := gp200KindNamed(t, name); kind != cookbook.KindAmp {
			t.Errorf("%s kind = %q, want %q", name, kind, cookbook.KindAmp)
		}
	}
}

// gp200KindNamed finds one GP-200 ingredient by model name and returns its kind.
func gp200KindNamed(t *testing.T, name string) string {
	t.Helper()
	items, err := Lookup("gp200")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	for _, item := range items {
		if item.Name == name {
			return item.Kind
		}
	}
	t.Fatalf("the GP-200 catalog has no %s", name)
	return ""
}
