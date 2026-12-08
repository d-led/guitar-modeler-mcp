package configure

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// TUI answers the questions from an input that is not a terminal: a script
// sending numbers, one per question. The interactive wizard is what a person
// gets; this is what a pipe gets.
type TUI struct {
	In     io.Reader
	Out    io.Writer
	reader *bufio.Reader
}

// NewTUI is the pipe wizard over any reader.
func NewTUI(in io.Reader, out io.Writer) TUI {
	return NewTUIFrom(bufio.NewReader(in), out)
}

// NewTUIFrom is the pipe wizard over a reader that has already been looked at, so
// a caller can check for an answer without losing the first byte of it.
func NewTUIFrom(reader *bufio.Reader, out io.Writer) TUI {
	return TUI{In: reader, Out: out, reader: reader}
}

// Choose shows the options as a numbered list and takes the number beside the one
// wanted.
func (t TUI) Choose(header string, options []string) (string, error) {
	if len(options) == 0 {
		return "", fmt.Errorf("%s has nothing to offer", header)
	}
	_, _ = fmt.Fprint(t.Out, numbered(header, options)+"\n> ")
	line, err := t.readLine()
	if line == "" && err != nil {
		return "", fmt.Errorf("%w: %s", ErrNoInput, header)
	}
	index, err := strconv.Atoi(line)
	if err != nil || index < 1 || index > len(options) {
		return "", fmt.Errorf("%s wants one of 1 to %d, and %q is not", header, len(options), line)
	}
	return options[index-1], nil
}

// Number asks for a number, offering def so enter alone is an answer.
func (t TUI) Number(header string, def float64) (float64, error) {
	_, _ = fmt.Fprintf(t.Out, "%s [%g]: ", header, def)
	line, err := t.readLine()
	if line == "" && err != nil {
		return 0, err
	}
	if line == "" {
		return def, nil
	}
	value, err := strconv.ParseFloat(line, 64)
	if err != nil {
		return 0, fmt.Errorf("%s wants a number, and %q is not one", header, line)
	}
	return value, nil
}

// readLine reads one line and trims it. The same buffered reader serves every
// question, so a pipe does not lose what it already sent.
func (t TUI) readLine() (string, error) {
	if t.reader == nil {
		t.reader = bufio.NewReader(t.In)
	}
	line, err := t.reader.ReadString('\n')
	return strings.TrimSpace(line), err
}

// ErrCancelled is a person leaving the wizard, which is not a failure of the
// tool.
var ErrCancelled = fmt.Errorf("cancelled")

// ErrNoInput is a wizard with nobody answering: the input ended before the
// questions did.
var ErrNoInput = fmt.Errorf("no answer arrived on the input")

// numbered is the options as a list a script can answer, one number per line.
func numbered(header string, options []string) string {
	lines := make([]string, 0, len(options)+1)
	lines = append(lines, header)
	for i, option := range options {
		lines = append(lines, fmt.Sprintf("%d) %s", i+1, option))
	}
	return strings.Join(lines, "\n")
}
