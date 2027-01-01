package cmd

import (
	"os"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// runChatWithInput runs a command with the lines a test types, and keeps both
// streams: the report on stdout and the console's answers on stderr.
func runChatWithInput(t *testing.T, input string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut strings.Builder
	root := newRootCmd()
	root.SetOut(&out)
	root.SetErr(&errOut)
	root.SetIn(strings.NewReader(input))
	root.SetArgs(args)
	err = root.Execute()
	return out.String(), errOut.String(), err
}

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

// TestATightDjentConversationWritesThePreset is the whole console journey on one
// tone: a sentence, `write`, a Mooer preset written for the GE200.
func TestATightDjentConversationWritesThePreset(t *testing.T) {
	dir := t.TempDir()

	stdout, _, err := runChatWithInput(t, "a tight djent for a ge200\nwrite\n", "chat", "--out", dir)
	if err != nil {
		t.Fatalf("chat: %v", err)
	}

	report := decodeSketchReport(t, stdout)
	if report.Device != "Mooer GE200" {
		t.Errorf("device = %q, want the GE200 named in the sentence", report.Device)
	}
	if !strings.HasSuffix(report.DeviceFile, ".mo") {
		t.Errorf("device file = %q, want the GE200's own .mo", report.DeviceFile)
	}
	for _, path := range []string{report.Intermediate, report.DeviceFile} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("the console promised %q: %v", path, err)
		}
	}

	draft, err := xchange.ReadFile(report.Intermediate)
	if err != nil {
		t.Fatalf("read the draft: %v", err)
	}
	amp := blockOfRoleIn(t, draft, "amp")
	if amp.Hint == nil || amp.Hint.Ingredient != "highgain" {
		t.Errorf("a djent tone should ask for the high-gain class, got hint %+v", amp.Hint)
	}
}

// TestATightDjentConversationSaysWhereAndDrawsTheChain: the feedback a console
// needs after `write` - what was heard, the device and both files, and the chain
// they hold.
func TestATightDjentConversationSaysWhereAndDrawsTheChain(t *testing.T) {
	dir := t.TempDir()

	stdout, stderr, err := runChatWithInput(t, "a tight djent for a ge200\nwrite\n", "chat", "--out", dir)
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	report := decodeSketchReport(t, stdout)
	draft, err := xchange.ReadFile(report.Intermediate)
	if err != nil {
		t.Fatalf("read the draft: %v", err)
	}
	amp := blockOfRoleIn(t, draft, "amp")

	for _, want := range []string{
		"heard: ",
		"gain highgain",
		"device ge200",
		`wrote "` + draft.Name + `" for Mooer GE200`,
		report.Intermediate,
		report.DeviceFile,
		"chain:",
		amp.Model,
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("the console did not say %q:\n%s", want, stderr)
		}
	}
}

// TestATightDjentLeavesNoRoomBehind: "tight" is how a djent tone is played, not a
// request for a small room; the space stays dry unless the sentence names one.
func TestATightDjentLeavesNoRoomBehind(t *testing.T) {
	_, stderr, err := runChatWithInput(t, "a tight djent for a ge200\nwrite\n", "chat", "--out", t.TempDir())
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	if strings.Contains(stderr, "space ") {
		t.Fatalf("tight should not name a space:\n%s", stderr)
	}
}

// TestAConversationChangesItsMind: a later line replaces an earlier answer, and
// the console reports both.
func TestAConversationChangesItsMind(t *testing.T) {
	dir := t.TempDir()

	stdout, stderr, err := runChatWithInput(t, "a crunch with a plate for a ge200\nactually make it a lead tone\nwrite\n", "chat", "--out", dir)
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	report := decodeSketchReport(t, stdout)
	draft, err := xchange.ReadFile(report.Intermediate)
	if err != nil {
		t.Fatalf("read the draft: %v", err)
	}
	if !strings.Contains(stderr, "gain crunch") || !strings.Contains(stderr, "gain highgain") {
		t.Fatalf("the console should report both gain changes:\n%s", stderr)
	}
	if draft.Name != "Highgain plate" {
		t.Fatalf("draft = %q, want the later word in the name", draft.Name)
	}
}
