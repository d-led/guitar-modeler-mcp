package chat

import (
	"bytes"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/configure"
)

// TestTheConsoleOpensWithExampleSentences is the greeting a person sees before
// typing: the console is asked for a sentence, so it shows what one looks like
// and says which words end the conversation.
func TestTheConsoleOpensWithExampleSentences(t *testing.T) {
	var out bytes.Buffer
	if _, _, err := RunConsole(newConsoleTestConversation(), strings.NewReader("quit\n"), &out); err != nil {
		t.Fatalf("console: %v", err)
	}

	lines := spokenLines(t, out.String())
	if !strings.Contains(strings.ToLower(lines[0]), "for example") {
		t.Errorf("first line = %q, want the offer of an example", lines[0])
	}
	for _, example := range Examples() {
		if !containsLine(lines, "  "+example) {
			t.Errorf("the greeting does not show %q:\n%s", example, out.String())
		}
	}
	if last := lines[len(lines)-1]; !strings.Contains(last, "`write`") || !strings.Contains(last, "`quit`") || !strings.Contains(last, "`help`") {
		t.Errorf("last line = %q, want the words that end it and the one that lists them", last)
	}
}

// TestHelpListsEveryWordTheChatHears: `help` is the vocabulary - each answer named
// beside the thing it fills - so a person who does not know what to type is never left
// guessing. A device is offered by the name printed on it as well as by its id.
func TestHelpListsEveryWordTheChatHears(t *testing.T) {
	var out bytes.Buffer
	if _, _, err := RunConsole(newConsoleTestConversation(), strings.NewReader("help\nquit\n"), &out); err != nil {
		t.Fatalf("console: %v", err)
	}

	printed := out.String()
	for _, slot := range Slots() {
		if !strings.Contains(printed, string(slot)) {
			t.Errorf("help does not name the %s slot:\n%s", slot, printed)
		}
	}
	for _, answer := range []string{"clean", "highgain", "big hall", "slapback", "in tempo", "eighth triplet", "bass", "Mooer GE200"} {
		if !strings.Contains(printed, answer) {
			t.Errorf("help does not offer %q:\n%s", answer, printed)
		}
	}
	if !strings.Contains(printed, "`write`") || !strings.Contains(printed, "`quit`") {
		t.Errorf("help does not say how to end the conversation:\n%s", printed)
	}
}

// TestEveryExampleIsAWholeConversation is the promise the greeting makes: an
// example that was copied back has nothing left to ask, so it becomes a preset
// without a second sentence.
func TestEveryExampleIsAWholeConversation(t *testing.T) {
	for _, example := range Examples() {
		t.Run(example, func(t *testing.T) {
			turn := newConsoleTestConversation().Say(example)

			if !turn.Ready {
				t.Fatalf("open %s after %q, want nothing left to ask", turn.Open, example)
			}
			if len(turn.Missed) != 0 {
				t.Errorf("missed %v in %q, want every word understood", turn.Missed, example)
			}
			if len(turn.Heard) < 2 {
				t.Errorf("heard %v in %q, want the sentence to name more than one answer", turn.Heard, example)
			}
		})
	}
}

func newConsoleTestConversation() *Conversation {
	return NewConversation(DefaultScorer(), Values(), configure.Answers{})
}

func spokenLines(t *testing.T, text string) []string {
	t.Helper()
	return strings.Split(strings.TrimRight(text, "\n"), "\n")
}

func containsLine(lines []string, want string) bool {
	for _, line := range lines {
		if line == want {
			return true
		}
	}
	return false
}
