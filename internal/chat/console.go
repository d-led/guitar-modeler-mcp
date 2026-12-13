package chat

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/configure"
)

// Lines is what a person hears after a sentence: the answers it added, the words
// that did not land with the nearest answer offered, and the question still open
// or the word that the preset is whole.
func (t Turn) Lines() []string {
	var lines []string
	if heard := heardLine(t.Heard); heard != "" {
		lines = append(lines, heard)
	}
	if missed := missedLine(t); missed != "" {
		lines = append(lines, missed)
	}
	if t.Ready {
		return append(lines, "ready: say `write` to make the preset")
	}
	if t.Open != "" {
		return append(lines, QuestionText(t.Open, t.Options))
	}
	return lines
}

// heardLine names the answers one sentence added, or "" when it added none.
func heardLine(matches []Match) string {
	heard := make([]string, 0, len(matches))
	for _, match := range matches {
		heard = append(heard, fmt.Sprintf("%s %s", match.Slot, match.Value))
	}
	if len(heard) == 0 {
		return ""
	}
	return "heard: " + strings.Join(heard, ", ")
}

// missedLine names the words the vocabulary does not know, with the nearest answer
// offered beside them.
func missedLine(turn Turn) string {
	if len(turn.Missed) == 0 {
		return ""
	}
	line := "unknown: " + strings.Join(turn.Missed, ", ")
	if turn.Suggestion != "" {
		line += " - did you mean " + turn.Suggestion + "?"
	}
	return line
}

// examples are the sentences the console offers before anyone types: one for a
// clean, one for a gain character, one that names a note value and its tempo. Each
// of them fills enough answers to be written as it stands.
var examples = []string{
	"a warm clean with a hall and a slapback, for the Mooer GE200",
	"tight djent into the Gigboard",
	"edge of breakup with a plate and an eighth note delay at 140, on the Quad Cortex",
}

// Examples lists the sentences the console offers before the first turn.
func Examples() []string { return append([]string(nil), examples...) }

// Greeting is what a person hears first: how to talk to the chat, and what a
// sentence can say, because a player who is offered only a prompt types flags.
func Greeting() []string {
	lines := []string{"say what it should sound like, for example:"}
	for _, example := range examples {
		lines = append(lines, "  "+example)
	}
	return append(lines, "`write` when it sounds right, `quit` to stop")
}

// RunConsole is the console front end both binaries share: read sentences, print
// what each one did, and return the answers when the preset is whole. done is
// false when the person left without one.
func RunConsole(conversation *Conversation, in io.Reader, out io.Writer) (answers configure.Answers, done bool, err error) {
	if err := WriteLines(out, Greeting()); err != nil {
		return configure.Answers{}, false, err
	}
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		next, err := consoleLine(conversation, out, strings.ToLower(strings.TrimSpace(scanner.Text())))
		if err != nil {
			return configure.Answers{}, false, err
		}
		if next.stop {
			return next.answers, next.write, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return configure.Answers{}, false, err
	}
	state := conversation.State()
	if !state.Ready {
		return configure.Answers{}, false, fmt.Errorf("stopped before the preset was whole: %s", QuestionText(state.Open, state.Options))
	}
	return state.Answers, true, nil
}

// consoleAction is what one line did: whether it ended the conversation and, if
// so, whether there is a preset to write.
type consoleAction struct {
	stop    bool
	write   bool
	answers configure.Answers
}

// consoleLine handles one line of the console.
func consoleLine(conversation *Conversation, out io.Writer, line string) (consoleAction, error) {
	switch line {
	case "":
		return consoleAction{}, WriteLines(out, conversation.State().Lines())
	case "quit", "exit":
		return consoleAction{stop: true}, nil
	case "write", "go", "done":
		turn := conversation.State()
		if !turn.Ready {
			return consoleAction{}, WriteLines(out, turn.Lines())
		}
		return consoleAction{stop: true, write: true, answers: turn.Answers}, nil
	}
	return consoleAction{}, WriteLines(out, conversation.Say(line).Lines())
}

// WriteLines prints a turn's lines, one per line.
func WriteLines(w io.Writer, lines []string) error {
	for _, line := range lines {
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return nil
}
