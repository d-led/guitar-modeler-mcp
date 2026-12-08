package cmd

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// The words-to-preset mapping is a lookup, not a guess: a gain character, a
// space and an echo go in, the device's own models and numbers come out. These
// pin the models, so a catalog or matcher change that quietly re-aims a word is
// a failing test rather than a worse preset.
func TestTheGainWordDecidesTheAmpWhereTheCatalogSaysSo(t *testing.T) {
	choices := []struct{ device, gain, amp string }{
		{"gigboard", "clean", "11 EPB II Clean"},
		{"gigboard", "crunch", "11 EPB II Crunch"},
		{"gigboard", "highgain", "11 EPB II Hi-Lead"},
		{"thr", "clean", "CLEAN CLASSIC"},
		{"thr", "crunch", "CRUNCH CLASSIC"},
		{"thr", "highgain", "HI GAIN CLASSIC"},
	}

	for _, choice := range choices {
		draft := configureDraft(t, choice.device, choice.gain)
		if amp := blockOfRoleIn(t, draft, "amp"); amp.Model != choice.amp {
			t.Errorf("%s at %s played %q, want %q", choice.gain, choice.device, amp.Model, choice.amp)
		}
	}
}

// TestAWordIsHonouredByTheClassTheCatalogStates: a gain word reaches an amp the
// device's own catalog classes that way, whether it says so in a gain field, in
// the model's name or in the manual's description of it.
func TestAWordIsHonouredByTheClassTheCatalogStates(t *testing.T) {
	out, err := runCLIOutput("configure", "--device", "gp200", "--gain", "highgain",
		"--room", "hall", "--echo", "no echo", "--out", t.TempDir())
	if err != nil {
		t.Fatalf("configure for the GP-200: %v", err)
	}

	preset := readPreset(t, decodeSketchReport(t, out).Intermediate)
	amp := blockOfRoleIn(t, preset, "amp")
	catalog, err := ingredients.Lookup("gp200")
	if err != nil {
		t.Fatalf("read the GP-200 catalog: %v", err)
	}
	for _, item := range catalog {
		if item.Kind == cookbook.KindAmp && item.Name == amp.Model {
			if !containsTag(item.Tags, "highgain") {
				t.Errorf("%s is not a high-gain amp: %v", amp.Model, item.Tags)
			}
			return
		}
	}
	t.Fatalf("the draft plays %q, which the GP-200 catalog does not list", amp.Model)
}

// containsTag reports whether a catalog entry carries a tag.
func containsTag(tags []string, want string) bool {
	for _, tag := range tags {
		if tag == want {
			return true
		}
	}
	return false
}

// configureDraft runs the words path and returns the neutral preset it wrote.
func configureDraft(t *testing.T, device, gain string) xchange.Preset {
	t.Helper()

	out, err := runCLIOutput("configure", "--device", device, "--gain", gain,
		"--room", "hall", "--echo", "no echo", "--out", t.TempDir())
	if err != nil {
		t.Fatalf("configure %s at %s: %v", gain, device, err)
	}
	draft, err := xchange.ReadFile(decodeSketchReport(t, out).Intermediate)
	if err != nil {
		t.Fatalf("read the draft: %v", err)
	}
	return draft
}
