package configure

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// Terminal is the wizard on a real terminal: the arrow keys move, enter picks,
// a number picks in one press and q leaves. The terminal is put into raw mode
// for the duration, so the keys arrive one at a time instead of a line at a
// time.
type Terminal struct {
	TUI
	file  *os.File
	state *term.State
}

// NewTerminal takes the terminal over. Restore must be called when the wizard
// is done, even on error, or the shell is left without echo.
func NewTerminal(file *os.File, out io.Writer) *Terminal {
	t := &Terminal{TUI: NewTUI(file, out), file: file}
	if state, err := term.MakeRaw(int(file.Fd())); err == nil {
		t.state = state
	}
	return t
}

// Restore gives the terminal back to the shell.
func (t *Terminal) Restore() {
	if t.state != nil {
		_ = term.Restore(int(t.file.Fd()), t.state)
		t.state = nil
	}
	_, _ = fmt.Fprint(t.Out, "\r")
}

// IsTerminal is true, which is what makes the wizard use arrow keys.
func (t *Terminal) IsTerminal() bool { return true }

// ReadKey reads one key press and names it: the four arrows, enter, quit, or the
// character itself.
func (t *Terminal) ReadKey() (string, error) {
	key, err := readKey(t.file)
	if err != nil {
		return "", err
	}
	return key, nil
}

// readKey turns one press from the terminal into a name.
func readKey(r io.Reader) (string, error) {
	buffer := make([]byte, 1)
	if _, err := io.ReadFull(r, buffer); err != nil {
		return "", err
	}
	switch buffer[0] {
	case 13, 10:
		return "enter", nil
	case 'q', 3:
		return "quit", nil
	case 27:
		return escapeKey(r)
	case 'j':
		return "down", nil
	case 'k':
		return "up", nil
	}
	return string(buffer[0]), nil
}

// escapeKey reads the rest of an arrow key, or reports the bare escape as quit.
func escapeKey(r io.Reader) (string, error) {
	rest := make([]byte, 2)
	if _, err := io.ReadFull(r, rest); err != nil {
		return "quit", nil
	}
	switch string(rest) {
	case "[A":
		return "up", nil
	case "[B":
		return "down", nil
	}
	return "quit", nil
}

// NewTUI is the wizard over any reader, which is how a pipe answers it.
func NewTUI(in io.Reader, out io.Writer) TUI {
	return NewTUIFrom(bufio.NewReader(in), out)
}

// NewTUIFrom is the wizard over a reader that has already been looked at, so a
// caller can check for an answer without losing the first byte of it.
func NewTUIFrom(reader *bufio.Reader, out io.Writer) TUI {
	return TUI{In: reader, Out: out, reader: reader}
}
