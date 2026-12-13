package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/thr"
)

// `thr card` is the CLI face of thr_setup_card, and it has to write what the amp
// has: the spring's own length knob, and neither of the rows the old card
// invented for a reverb that cannot store them.
func TestThrCardWritesTheSpringKnobsTheAmpHas(t *testing.T) {
	dir := t.TempDir()
	out, err := runCLIOutput("thr", "card",
		"--name", "Cory Wong Clean v2",
		"--amp", "CLEAN CLASSIC",
		"--cab", "American 2x12",
		"--gain", "40", "--master", "100",
		"--reverb", "Spring", "--reverb-decay", "30",
		"--reverb-predelay", "45", "--reverb-tone", "55", "--reverb-mix", "20",
		"--out", dir)
	if err != nil {
		t.Fatalf("thr card: %v\n%s", err, out)
	}

	card := readFile(t, filepath.Join(dir, "Cory Wong Clean v2.thr.html"))
	for _, want := range []string{"Reverb: 30", "Tone: 55", "Mix: 20"} {
		if !strings.Contains(card, want) {
			t.Fatalf("card missing %q:\n%s", want, card)
		}
	}
	if strings.Contains(card, "Pre-Delay") {
		t.Fatalf("a spring reverb has no Pre-Delay, but the card printed one:\n%s", card)
	}

	preset := readFile(t, filepath.Join(dir, "Cory Wong Clean v2.thrl6p"))
	decoded, err := thr.UnmarshalThrl6p([]byte(preset))
	if err != nil {
		t.Fatalf("decode the preset: %v", err)
	}
	if decoded.ReverbParams.Decay != 30 || decoded.ReverbParams.Mix != 20 {
		t.Fatalf("spring knobs = %+v, want length 30 and mix 20", decoded.ReverbParams)
	}
	if decoded.AmpParams.Gain != 40 || decoded.AmpParams.Master != 100 {
		t.Fatalf("amp knobs = %+v, want gain 40 and master 100", decoded.AmpParams)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(body)
}
