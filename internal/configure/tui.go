package configure

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// TUI is the wizard a person can use with nothing installed: the same questions
// as the flags, answered with the arrow keys on a terminal and with a number
// when the input is a pipe.
type TUI struct {
	In     io.Reader
	Out    io.Writer
	reader *bufio.Reader
}

// Choose shows the options and returns the picked one.
func (t TUI) Choose(header string, options []string) (string, error) {
	if len(options) == 0 {
		return "", fmt.Errorf("%s has nothing to offer", header)
	}
	menu := NewMenu(header, options)
	if keyed, ok := t.In.(keyReader); ok && keyed.IsTerminal() {
		return t.chooseWithKeys(&menu)
	}
	return t.chooseWithNumber(&menu)
}

// Number asks for a number, offering def so enter alone is an answer.
func (t TUI) Number(header string, def float64) (float64, error) {
	_, _ = fmt.Fprintf(t.Out, "%s [%g]: ", header, def)
	line, err := t.readLine()
	if err != nil && line == "" {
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

// keyReader is a reader that can also say whether it is a terminal, which is
// what decides between arrow keys and numbers.
type keyReader interface {
	ReadKey() (string, error)
	IsTerminal() bool
}

// chooseWithNumber draws the options as a list and takes the number beside the
// one wanted.
func (t TUI) chooseWithNumber(menu *Menu) (string, error) {
	_, _ = fmt.Fprint(t.Out, menu.Numbered()+"\n> ")
	line, err := t.readLine()
	if line == "" && err != nil {
		return "", fmt.Errorf("%w: %s", ErrNoInput, menu.header)
	}
	index, err := strconv.Atoi(line)
	if err != nil || index < 1 || index > len(menu.options) {
		return "", fmt.Errorf("%s wants one of 1 to %d, and %q is not", menu.header, len(menu.options), line)
	}
	return menu.options[index-1], nil
}

// chooseWithKeys draws the menu and moves the cursor until enter or a number
// picks an option.
func (t TUI) chooseWithKeys(menu *Menu) (string, error) {
	reader := t.In.(keyReader)
	draw := menuRepainter(menu, t.Out)
	draw()
	for {
		key, err := reader.ReadKey()
		if err != nil {
			return "", err
		}
		if picked, done, err := answerKey(menu, key); done {
			return picked, err
		}
		draw()
	}
}

// answerKey applies one key press: a move returns nothing, a pick or a number
// answers, and q leaves.
func answerKey(menu *Menu, key string) (string, bool, error) {
	switch key {
	case "up":
		menu.Up()
	case "down":
		menu.Down()
	case "enter":
		return menu.Pick(), true, nil
	case "quit":
		return "", true, ErrCancelled
	default:
		picked, chosen := menu.numberedPick(key)
		return picked, chosen, nil
	}
	return "", false, nil
}

// numberedPick answers a menu with the option beside a pressed digit.
func (m *Menu) numberedPick(key string) (string, bool) {
	index, err := strconv.Atoi(key)
	if err != nil || index < 1 || index > len(m.options) {
		return "", false
	}
	return m.options[index-1], true
}

// menuRepainter draws the menu in place, clearing the lines it drew before so
// the cursor moves instead of the menu scrolling.
func menuRepainter(menu *Menu, out io.Writer) func() {
	drawn := 0
	return func() {
		if drawn > 0 {
			_, _ = fmt.Fprintf(out, "\x1b[%dA\x1b[J", drawn)
		}
		_, _ = fmt.Fprint(out, menu.View())
		drawn = strings.Count(menu.View(), "\n")
	}
}

// ErrCancelled is a person leaving the wizard, which is not a failure of the
// tool.
var ErrCancelled = fmt.Errorf("cancelled")

// ErrNoInput is a wizard with nobody answering: the input ended before the
// questions did.
var ErrNoInput = fmt.Errorf("no answer arrived on the input")

// readLine reads one line and trims it. The same buffered reader serves every
// question, so a pipe does not lose what it already sent.
func (t TUI) readLine() (string, error) {
	if t.reader == nil {
		t.reader = bufio.NewReader(t.In)
	}
	line, err := t.reader.ReadString('\n')
	return strings.TrimSpace(line), err
}
