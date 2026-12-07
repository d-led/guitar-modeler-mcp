package configure

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// An Asker puts one question to a person and returns the answer. A terminal
// program answers it; the next one answers it from the flags. Keeping the two
// behind one interface is what stops the interactive path and the scripted path
// from drifting apart.
type Asker interface {
	Choose(header string, options []string) (string, error)
	Number(header string, def float64) (float64, error)
}

// Gum asks through charmbracelet/gum, which chooses with the arrow keys and
// takes a number in a one-line box.
type Gum struct{}

// Available reports whether the gum program is installed, so a caller can fall
// back to flags instead of failing.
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

// gum runs the program with the terminal attached, so the arrows and the
// cursor work, and reads back what it printed. No shell is involved and the
// arguments are the vocabulary above, never a string a person typed into a
// command.
func gum(args ...string) (string, error) {
	cmd := exec.Command("gum", args...) // #nosec G204 -- a fixed program and our own menu words
	cmd.Stdin, cmd.Stderr = os.Stdin, os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("gum %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Ask fills in whatever the flags left open, one question at a time. A nil
// asker means nobody is at the terminal: the answers stay as they are and Build
// names what is missing.
func Ask(asker Asker, devices []string, given Answers) (Answers, error) {
	if asker == nil {
		return given, nil
	}
	answers := given
	questions := []struct {
		value   *string
		header  string
		options []string
	}{
		{&answers.Device, "device to write", devices},
		{&answers.Instrument, "instrument", Instruments()},
		{&answers.Gain, "gain character", Gains()},
		{&answers.Room, "space", roomNames()},
		{&answers.Echo, "echo", echoNames()},
	}
	for _, question := range questions {
		if err := pick(asker, question.value, question.header, question.options); err != nil {
			return Answers{}, err
		}
	}
	return withTempo(asker, answers)
}

// withTempo asks for the beat and the note value, but only when the echo chosen
// is measured against them.
func withTempo(asker Asker, answers Answers) (Answers, error) {
	echo, err := findEcho(answers.Echo)
	if err != nil || !echo.FromTempo() {
		return answers, nil
	}
	if err := pick(asker, &answers.Division, "note value for the echo", divisionNames()); err != nil {
		return Answers{}, err
	}
	if answers.TempoBPM <= 0 {
		answers.TempoBPM, err = asker.Number("tempo, beats per minute", 120)
		if err != nil {
			return Answers{}, err
		}
	}
	return answers, nil
}

// pick asks only when no flag already answered the question.
func pick(asker Asker, value *string, header string, options []string) error {
	if normalise(*value) != "" {
		return nil
	}
	chosen, err := asker.Choose(header, options)
	if err != nil {
		return err
	}
	*value = chosen
	return nil
}

// roomNames, echoNames and divisionNames are the vocabulary as a menu.
func roomNames() []string { return names(len(Rooms()), func(i int) string { return Rooms()[i].Name }) }

func echoNames() []string {
	return names(len(Echoes()), func(i int) string { return Echoes()[i].Name })
}

func divisionNames() []string {
	return names(len(Divisions()), func(i int) string { return Divisions()[i].Name })
}

// names collects the vocabulary's words.
func names(n int, word func(int) string) []string {
	words := make([]string, n)
	for i := range words {
		words[i] = word(i)
	}
	return words
}
