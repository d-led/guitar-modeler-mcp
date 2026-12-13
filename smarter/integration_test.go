package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
)

// TestATightDjentConversation is the smarter binary's whole console journey on one
// tone: the sentences a person types, `write`, and the console naming the device,
// both files and the chain they hold. It needs the encoder, so it skips in CI.
func TestATightDjentConversation(t *testing.T) {
	models := modelDir(t)
	dir := t.TempDir()

	var stdout, stderr bytes.Buffer
	err := run([]string{"-out", dir, "-models", models},
		strings.NewReader("a tight djent for a ge200\nwrite\n"), &stdout, &stderr)
	if err != nil {
		t.Fatalf("smarter: %v", err)
	}

	var written sketch.Written
	if err := json.Unmarshal(stdout.Bytes(), &written); err != nil {
		t.Fatalf("the report is not the written preset: %v\n%s", err, stdout.String())
	}
	if written.Device != "Mooer GE200" {
		t.Errorf("device = %q, want the GE200 named in the sentence", written.Device)
	}
	if !strings.HasSuffix(written.DeviceFile, ".mo") {
		t.Errorf("device file = %q, want the GE200's own .mo", written.DeviceFile)
	}
	for _, path := range []string{written.Intermediate, written.DeviceFile} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("the console promised %q: %v", path, err)
		}
	}
	for _, want := range []string{`wrote "`, written.Intermediate, written.DeviceFile, "chain:", "E650 DS"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("the console did not say %q:\n%s", want, stderr.String())
		}
	}
}

// TestTheDownloadFlagFetchesTheEncoderAndStops is what scripts/build-smarter.sh
// leans on: the flag leaves the encoder in place, says where it is and writes no
// preset, and a second run reuses the conversion instead of downloading again.
func TestTheDownloadFlagFetchesTheEncoderAndStops(t *testing.T) {
	models := modelDir(t)

	for attempt := 1; attempt <= 2; attempt++ {
		var stdout, stderr bytes.Buffer
		err := run([]string{"-download", "-models", models}, strings.NewReader(""), &stdout, &stderr)
		if err != nil {
			t.Fatalf("download, attempt %d: %v", attempt, err)
		}
		if stdout.Len() != 0 {
			t.Errorf("attempt %d wrote a report: %s", attempt, stdout.String())
		}
		if !strings.Contains(stderr.String(), models) {
			t.Errorf("attempt %d did not say where the encoder is: %q", attempt, stderr.String())
		}
	}
}

// modelDir is the encoder these tests need. They ask for it explicitly rather than
// reading the user's cache, so a test cannot quietly pass on a directory it did not
// ask for.
func modelDir(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("SMARTER_MODEL_DIR")
	if dir == "" {
		t.Skip("set SMARTER_MODEL_DIR to a filled models directory to run the smarter integration test")
	}
	return dir
}
