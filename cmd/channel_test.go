package cmd

import (
	"strings"
	"testing"
)

// The side channel is the cheapest way to hear a panned part: what both sides
// share cancels. A tone that sits in the middle therefore leaves silence.
func TestAnalyzeTheSideChannelCancelsACentredTone(t *testing.T) {
	file := writeCentredStereoAt(t, 220, 0.5)

	out, err := runCLIOutput("analyze", file, "--channel", "side")
	if err != nil {
		t.Fatalf("analyze --channel side: %v", err)
	}
	profile := decodeOutput(t, out)
	loudness, _ := profile["loudness"].(map[string]any)
	if integrated, _ := loudness["integrated_lufs"].(map[string]any); integrated["confidence"] != 0.0 {
		t.Fatalf("a centred tone left loudness in the side channel: %s", out)
	}
}

func TestAnalyzeTheDownmixOfACentredToneStillHearsIt(t *testing.T) {
	file := writeCentredStereoAt(t, 220, 0.5)

	out, err := runCLIOutput("analyze", file, "--channel", "mix")
	if err != nil {
		t.Fatalf("analyze --channel mix: %v", err)
	}
	loudness, _ := decodeOutput(t, out)["loudness"].(map[string]any)
	if integrated, _ := loudness["integrated_lufs"].(map[string]any); integrated["confidence"] == 0.0 {
		t.Fatalf("the downmix lost a tone it carries: %s", out)
	}
}

func TestAnalyzeRefusesASideChannelOfAMonoFile(t *testing.T) {
	_, err := runCLIOutput("analyze", writeToneWAV(t), "--channel", "side")
	if err == nil {
		t.Fatal("analyze read a side channel from a mono file")
	}
	if !strings.Contains(err.Error(), "side") || !strings.Contains(err.Error(), "mono") {
		t.Fatalf("error does not say what is wrong: %v", err)
	}
}

// The window flags are how a caller analyses one passage instead of cutting the
// file with another tool first.
func TestAnalyzeTheWindowSkipsWhatComesBeforeIt(t *testing.T) {
	file := writeBurstTone(t)

	full, err := runCLIOutput("analyze", file)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if !loudnessMeasured(t, full) {
		t.Fatalf("the full file lost its burst: %s", full)
	}

	past, err := runCLIOutput("analyze", file, "--start", "0.6", "--duration", "0.3")
	if err != nil {
		t.Fatalf("analyze --start: %v", err)
	}
	if loudnessMeasured(t, past) {
		t.Fatalf("the window over the silence still reported loudness: %s", past)
	}
}

// loudnessMeasured reports whether the profile carried a gated loudness.
func loudnessMeasured(t *testing.T, out string) bool {
	t.Helper()
	loudness, _ := decodeOutput(t, out)["loudness"].(map[string]any)
	integrated, _ := loudness["integrated_lufs"].(map[string]any)
	return integrated["confidence"] != 0.0
}
