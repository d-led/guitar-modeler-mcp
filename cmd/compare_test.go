package cmd

import (
	"math"
	"testing"
)

// The question a null test answers: is this the same take with only the gain
// moved? A float bounce, because a 16-bit copy at half level also moves the
// noise floor, which is a property of the file and not of the take.
func TestCompareReadsALevelChangeAsTheSameTake(t *testing.T) {
	loud, quiet := writeFloatToneAt(t, 110, 0.8), writeFloatToneAt(t, 110, 0.4)

	out, err := runCLIOutput("compare", loud, quiet, "--input", "di")
	if err != nil {
		t.Fatalf("compare: %v", err)
	}
	comparison := decodeOutput(t, out)
	if comparison["same"] != true {
		t.Fatalf("same = %v, want true; differing %v", comparison["same"], comparison["differing"])
	}
	if got := levelDeltaOf(t, comparison, "integrated_lufs"); math.Abs(got-(-6.02)) > 0.3 {
		t.Fatalf("integrated level delta = %.2f LU, want about -6.02", got)
	}
	if got := levelDeltaOf(t, comparison, "true_peak_dbtp"); math.Abs(got-(-6.02)) > 0.3 {
		t.Fatalf("true peak delta = %.2f dB, want about -6.02", got)
	}
}

func TestCompareNamesWhatMovedWhenTheToneChanges(t *testing.T) {
	low, high := writeFloatToneAt(t, 110, 0.5), writeFloatToneAt(t, 220, 0.5)

	out, err := runCLIOutput("compare", low, high, "--input", "di")
	if err != nil {
		t.Fatalf("compare: %v", err)
	}
	comparison := decodeOutput(t, out)
	if comparison["same"] != false {
		t.Fatalf("same = %v, want false for two different tones", comparison["same"])
	}
	if _, named := namesOf(t, comparison, "differing")["instrument.f0_median_hz"]; !named {
		t.Fatalf("differing = %v, want the median f0 named", comparison["differing"])
	}
}

func levelDeltaOf(t *testing.T, comparison map[string]any, field string) float64 {
	t.Helper()
	level, ok := comparison["level"].(map[string]any)[field].(map[string]any)
	if !ok {
		t.Fatalf("level.%s is missing from %v", field, comparison["level"])
	}
	return level["value"].(float64)
}

func namesOf(t *testing.T, comparison map[string]any, field string) map[string]bool {
	t.Helper()
	entries, _ := comparison[field].([]any)
	names := make(map[string]bool, len(entries))
	for _, entry := range entries {
		names[entry.(map[string]any)["name"].(string)] = true
	}
	return names
}
