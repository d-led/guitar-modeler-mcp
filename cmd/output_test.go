package cmd

import (
	"encoding/json"
	"strings"
	"testing"
)

// Every command answers on the writer it was given, so a caller that redirects
// the command's output sees the answer instead of the process's stdout.
func TestCommandsAnswerOnTheirOwnWriter(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"a listing of the device registry", []string{"device", "list"}, "gigboard"},
		{"a listing of the catalog", []string{"catalog", "amps"}, "82 Lead 800"},
		{"the effect placement guide", []string{"fx-placement"}, "pre-amp"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runCLIOutput(tc.args...)
			if err != nil {
				t.Fatalf("%v: %v", tc.args, err)
			}
			if !strings.Contains(out, tc.want) {
				t.Fatalf("output does not mention %q:\n%s", tc.want, out)
			}
			var decoded any
			if err := json.Unmarshal([]byte(out), &decoded); err != nil {
				t.Fatalf("output is not JSON: %v\n%s", err, out)
			}
		})
	}
}
