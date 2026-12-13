package cmd

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// `chat` is another way to fill the configurator's answers: a sentence names the
// gain, the space and the echo, and the written preset is the one the flags would
// have made.
func TestChatTurnsASentenceIntoAPreset(t *testing.T) {
	dir := t.TempDir()

	out, err := runCLIOutput("chat", "--say", "a warm clean with a big hall and a slapback, for a gigboard", "--out", dir)
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	report := decodeSketchReport(t, out)
	draft, err := xchange.ReadFile(report.Intermediate)
	if err != nil {
		t.Fatalf("read the draft: %v", err)
	}

	if draft.Name != "Clean big hall" {
		t.Errorf("the draft should be named after what was heard, got %q", draft.Name)
	}
	delay := blockNamed(t, draft, "Delay")
	if got := delay.Params[0]; got.Canonical != "time" || got.Value != 110 {
		t.Errorf("a slapback is a fixed 110 ms, got %+v", got)
	}
}

// TestChatNamesTheQuestionItStillNeeds: a sentence that leaves the draft without
// a gain character says so, rather than writing something nobody asked for.
func TestChatNamesTheQuestionItStillNeeds(t *testing.T) {
	_, err := runCLIOutput("chat", "--say", "a big hall for a gigboard")
	if err == nil {
		t.Fatal("a preset with no gain character should not be written")
	}
	if !strings.Contains(err.Error(), "gain character") {
		t.Fatalf("the error should name the open question, got %q", err)
	}
}
