package configure

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Gum asks through charmbracelet/gum, which chooses with the arrow keys and
// takes a number in a one-line box. It is the wizard a person gets when they have
// installed it; the built-in Terminal is what they get otherwise.
type Gum struct{}

// Available reports whether the gum program is installed, so a caller can fall
// back to the built-in wizard instead of failing.
func Available() bool {
	_, err := exec.LookPath("gum")
	return err == nil
}

// Choose shows the options and returns the one picked.
func (Gum) Choose(header string, options []string) (string, error) {
	return gum(append([]string{"choose", "--header", header}, options...)...)
}

// Number asks for a number, offering def so a person can press enter.
func (Gum) Number(header string, def float64) (float64, error) {
	text, err := gum("input", "--header", header, "--value", fmt.Sprintf("%g", def))
	if err != nil {
		return 0, err
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return 0, fmt.Errorf("%s wants a number, and %q is not one", header, text)
	}
	return value, nil
}

// gum runs the program with the terminal attached, so the arrows and the cursor
// work, and reads back what it printed. No shell is involved and the arguments
// are the vocabulary above, never a string a person typed into a command.
func gum(args ...string) (string, error) {
	cmd := exec.Command("gum", args...) // #nosec G204 -- a fixed program and our own menu words
	cmd.Stdin, cmd.Stderr = os.Stdin, os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("gum %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}
