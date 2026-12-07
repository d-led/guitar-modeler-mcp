package cmd

import (
	"encoding/json"
	"strings"
	"testing"
)

// `models` is the answer to "which name may I pass to --amp": without it a
// person is asked for a model with no way to see the names.
func TestModelsListsTheNamesADeviceAccepts(t *testing.T) {
	out, err := runCLIOutput("models", "gp200", "--kind", "amp", "mess4")
	if err != nil {
		t.Fatalf("models: %v", err)
	}
	var rows []modelRow
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("models should print rows: %v\n%s", err, out)
	}

	if len(rows) == 0 {
		t.Fatalf("the GP-200 models a Mesa Mark IV and nothing was listed:\n%s", out)
	}
	named := false
	for _, row := range rows {
		if rows[0].Kind != "amp" {
			t.Fatalf("kind = %q, and only amps were asked for", row.Kind)
		}
		if row.Model == "Mess4 LD" {
			named = true
		}
		if row.BasedOn == "" {
			t.Errorf("%q lists no hardware it emulates, which is how a model is chosen", row.Model)
		}
	}
	if !named {
		t.Errorf("Mess4 LD is missing from %v", rows)
	}
}

// TestModelsRefusesADeviceItDoesNotKnow: a mistyped device names the ones there
// are, like every other command.
func TestModelsRefusesADeviceItDoesNotKnow(t *testing.T) {
	_, err := runCLIOutput("models", "not-a-device")
	if err == nil {
		t.Fatal("there is no such device")
	}
	if !strings.Contains(err.Error(), "not-a-device") {
		t.Errorf("the error should name the device, got %q", err)
	}
}
