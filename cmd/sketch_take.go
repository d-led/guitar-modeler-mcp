package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// audioExtensions are the takes this tool can read, so the file menu offers only
// what it can actually analyse.
var audioExtensions = []string{".wav", ".mp3", ".flac", ".rf64"}

// askTake offers the recordings in the working directory, which is where a
// bounce or a phone export usually lands. With nothing to offer it says so
// rather than opening an empty menu.
func askTake() (string, error) {
	takes, err := takesIn(".")
	if err != nil {
		return "", err
	}
	if len(takes) == 0 {
		return "", fmt.Errorf("no recording here: name one, e.g. `sketch take.wav` (%s)",
			strings.Join(audioExtensions, ", "))
	}
	speaker, done := asker()
	defer done()
	if speaker == nil {
		if len(takes) == 1 {
			return takes[0], nil
		}
		return "", fmt.Errorf("%d recordings here and nobody can ask which: name one, e.g. `sketch %q`",
			len(takes), takes[0])
	}
	return speaker.Choose("recording to sketch", takes)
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
