package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/term"

	"github.com/d-led/guitar-modeler-mcp/internal/configure"
)

// audioExtensions are the takes this tool can read, so the file menu offers only
// what it can actually analyse.
var audioExtensions = []string{".wav", ".mp3", ".flac", ".rf64"}

// headerTake is the wizard question for the recording to sketch.
const headerTake = "recording to sketch"

// askTake offers the recordings in the working directory, which is where a bounce
// or a phone export usually lands. With nothing to offer it says so rather than
// opening an empty menu.
func askTake() (string, error) {
	takes, err := takesIn(".")
	if err != nil {
		return "", err
	}
	switch {
	case len(takes) == 0:
		return "", fmt.Errorf("no recording here: name one, e.g. `sketch take.wav` (%s)",
			strings.Join(audioExtensions, ", "))
	case len(takes) == 1:
		return takes[0], nil
	case !term.IsTerminal(int(os.Stdin.Fd())):
		return "", fmt.Errorf("%d recordings here and no terminal to ask in: name one, e.g. `sketch %q`",
			len(takes), takes[0])
	}
	answers, err := configure.AskWizard(os.Stdin, os.Stderr, func(map[string]string) []configure.Step {
		return []configure.Step{{Header: headerTake, Options: takes}}
	})
	if err != nil {
		return "", err
	}
	return answers[headerTake], nil
}

// takesIn lists the readable recordings in a directory, by name.
func takesIn(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	takes := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && readableAudio(entry.Name()) {
			takes = append(takes, entry.Name())
		}
	}
	sort.Strings(takes)
	return takes, nil
}

// readableAudio reports whether a file name carries one of the extensions this
// tool reads.
func readableAudio(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	for _, known := range audioExtensions {
		if ext == known {
			return true
		}
	}
	return false
}
