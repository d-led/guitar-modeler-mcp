package cmd

import (
	"encoding/json"
	"testing"
)

// TestModelsTakesTheNameTheToolPrints: a draft that refuses a model points the
// reader at "models <device>", naming the device as the report did, so that
// spelling has to work.
func TestModelsTakesTheNameTheToolPrints(t *testing.T) {
	out, err := runCLIOutput("models", "Valeton GP-200", "Tweedy")
	if err != nil {
		t.Fatalf("models: %v", err)
	}

	var rows []modelRow
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("models printed %q, which is not a model list: %v", out, err)
	}
	if len(rows) == 0 || rows[0].Model != "Tweedy" {
		t.Fatalf("rows = %+v, want the Tweed Deluxe model", rows)
	}
}
