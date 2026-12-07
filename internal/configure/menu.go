package configure

import (
	"fmt"
	"strings"
)

// Menu is a choice at a terminal: the options, where the cursor is, and the
// lines that show it. Keeping the drawing away from the keys is what lets the
// navigation be tested without a terminal.
type Menu struct {
	header  string
	options []string
	cursor  int
}

// NewMenu starts on the first option, which is the one the caller means as the
// default.
func NewMenu(header string, options []string) Menu {
	return Menu{header: header, options: options}
}

// Down moves the cursor one option down and wraps, so the first option is one
// key away from the last.
func (m *Menu) Down() {
	if len(m.options) > 0 {
		m.cursor = (m.cursor + 1) % len(m.options)
	}
}

// Up moves the cursor one option up and wraps.
func (m *Menu) Up() {
	if len(m.options) > 0 {
		m.cursor = (m.cursor + len(m.options) - 1) % len(m.options)
	}
}

// Pick is the option under the cursor, empty when there is nothing to pick.
func (m *Menu) Pick() string {
	if len(m.options) == 0 {
		return ""
	}
	return m.options[m.cursor]
}

// Choose sets the cursor on the option called name, so a number key can answer
// in one press.
func (m *Menu) Choose(name string) bool {
	for i, option := range m.options {
		if option == name {
			m.cursor = i
			return true
		}
	}
	return false
}

// View is the question and its options, one per line, the cursor marked with an
// arrow so it survives a monochrome terminal.
func (m *Menu) View() string {
	lines := make([]string, 0, len(m.options)+1)
	lines = append(lines, m.header)
	for i, option := range m.options {
		line := "    " + option
		if i == m.cursor {
			line = "  ▸ " + option
		}
		lines = append(lines, line)
	}
	lines = append(lines, "  ↑↓ move, enter choose, q cancel")
	return strings.Join(lines, "\n") + "\n"
}

// Numbered writes the options as a numbered list, which is the way a choice can
// be read when the input is a pipe rather than a terminal.
func (m *Menu) Numbered() string {
	lines := make([]string, 0, len(m.options)+1)
	lines = append(lines, m.header)
	for i, option := range m.options {
		lines = append(lines, fmt.Sprintf("%d) %s", i+1, option))
	}
	return strings.Join(lines, "\n")
}
