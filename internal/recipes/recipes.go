// Package recipes is the library of starting points: tones written down, named
// and tagged, so a person can pick one by what it is for instead of describing a
// sound from nothing.
//
// The content is ours. Every parameter was dialled here, on our own takes or on
// the published quick-reference sheets cited in an entry's note - never copied
// from someone else's preset collection.
package recipes

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
)

// CurrentVersion is the library format this build reads. A recipe written by
// another build is refused rather than half-read, the same rule the preset
// itself follows.
const CurrentVersion = 1

// Entry is one recipe in the library.
type Entry struct {
	// Name is what a person asks for, e.g. "High Gain Lead".
	Name string `json:"name"`
	// Version is the entry's format version.
	Version int `json:"version"`
	// Tags are what the recipe is for, beyond its gain class: "lead", "ambient",
	// "funk", "bass".
	Tags []string `json:"tags,omitempty"`
	// Keywords are the words a person with an idea types: what the effect does
	// ("ping pong", "delays that bounce"), the sound they have in mind, the name
	// they half remember. They are what a search answers, so a recipe nobody can
	// find by its idea is a recipe nobody uses.
	Keywords []string `json:"keywords,omitempty"`
	// When is one sentence saying when to reach for this recipe rather than the
	// next one, in the words a player would use.
	When string `json:"when,omitempty"`
	// Note says where the numbers come from.
	Note string `json:"note"`
	// Recipe is the device-neutral tone.
	Recipe recipe.Recipe `json:"recipe"`
}

// libraryFS is the library folder this build ships. One file per idea is what
// makes a contribution a new file rather than an edit of a shared one, so two
// people adding a recipe never touch the same lines.
//
//go:embed data/*.json
var libraryFS embed.FS

// Load reads the library this build ships, refusing an entry it cannot trust.
func Load() ([]Entry, error) {
	names, err := fs.Glob(libraryFS, "data/*.json")
	if err != nil || len(names) == 0 {
		return nil, fmt.Errorf("recipes: the shipped library holds no recipe file: %w", err)
	}
	sort.Strings(names)
	var entries []Entry
	for _, name := range names {
		content, err := fs.ReadFile(libraryFS, name)
		if err != nil {
			return nil, fmt.Errorf("recipes: read %s: %w", name, err)
		}
		fileEntries, err := parse(content, name)
		if err != nil {
			return nil, err
		}
		entries = Merge(entries, fileEntries)
	}
	return entries, nil
}

// parse reads one library file, naming it in the first thing that is wrong with
// it, so a contribution that breaks the shelf is found by name.
func parse(content []byte, name string) ([]Entry, error) {
	var entries []Entry
	if err := json.Unmarshal(content, &entries); err != nil {
		return nil, fmt.Errorf("recipes: parse %s: %w", name, err)
	}
	for i, entry := range entries {
		if err := entry.validate(); err != nil {
			return nil, fmt.Errorf("recipes: %s entry %d: %w", name, i, err)
		}
	}
	return entries, nil
}

// LoadFile reads a library from disk, so a person can keep recipes of their own
// beside the ones this build ships. The format is the shipped library's own, so
// a harvested file opens in an editor and reads like the rest.
func LoadFile(path string) ([]Entry, error) {
	content, err := os.ReadFile(path) // #nosec G304 -- the path is the library a person named
	if err != nil {
		// The operating system's own message names the file and the reason, so a
		// second copy of the path reads as two different files.
		return nil, fmt.Errorf("recipes: %w", err)
	}
	return parse(content, path)
}

// SaveFile writes a library, so a harvested recipe is something a person can
// read, edit and keep.
func SaveFile(path string, entries []Entry) error {
	content, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return fmt.Errorf("recipes: write %s: %w", path, err)
	}
	if err := os.WriteFile(path, append(content, '\n'), 0o600); err != nil {
		return fmt.Errorf("recipes: write %s: %w", path, err)
	}
	return nil
}

// AddToFile adds an entry to a library file, creating the file when it is not
// there and replacing an entry of the same name, so harvesting the same preset
// twice updates what it wrote rather than duplicating it.
func AddToFile(path string, entry Entry) error {
	if err := entry.validate(); err != nil {
		return fmt.Errorf("recipes: %w", err)
	}
	entries, err := LoadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return SaveFile(path, Merge(entries, []Entry{entry}))
}

// Shelf is the library this build ships plus any files given, merged by name: a
// person's own take on a recipe wins over ours, so a harvested tone is never
// hidden behind a shipped one of the same name.
func Shelf(paths []string) ([]Entry, error) {
	entries, err := Load()
	if err != nil {
		return nil, err
	}
	for _, path := range paths {
		if strings.TrimSpace(path) == "" {
			continue
		}
		fileEntries, err := LoadFile(path)
		if err != nil {
			return nil, err
		}
		entries = Merge(entries, fileEntries)
	}
	return entries, nil
}

// Merge combines shelves, a later entry replacing an earlier one of the same
// name, and keeps them sorted so a listing reads the same however it was built.
func Merge(shelves ...[]Entry) []Entry {
	byName := map[string]Entry{}
	var order []string
	for _, shelf := range shelves {
		for _, entry := range shelf {
			key := strings.ToLower(strings.TrimSpace(entry.Name))
			if _, seen := byName[key]; !seen {
				order = append(order, key)
			}
			byName[key] = entry
		}
	}
	entries := make([]Entry, 0, len(order))
	for _, key := range order {
		entries = append(entries, byName[key])
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries
}

// validate reports the first thing that would make an entry unusable, so a
// broken library fails at load rather than at apply time.
func (e Entry) validate() error {
	if strings.TrimSpace(e.Name) == "" {
		return fmt.Errorf("a recipe needs a name")
	}
	if e.Version != CurrentVersion {
		return fmt.Errorf("%q is version %d, this build reads version %d", e.Name, e.Version, CurrentVersion)
	}
	if strings.TrimSpace(e.Recipe.GainClass) == "" {
		return fmt.Errorf("%q has no gain class", e.Name)
	}
	amp := false
	for _, ing := range e.Recipe.Ingredients {
		if ing.Kind == "amp" || ing.Kind == "bassamp" {
			amp = true
		}
	}
	if !amp {
		return fmt.Errorf("%q has no amp ingredient", e.Name)
	}
	return nil
}

// Draft builds a preset from a library entry. A profile is optional: with one,
// the front-panel knobs come from the recording and the recipe supplies the
// chain; without one, the device's own defaults stand and the draft says so.
func Draft(entry Entry, p *audio.Profile, device, name string, opts ...sketch.Option) (sketch.Result, error) {
	if strings.TrimSpace(name) == "" {
		name = entry.Name
	}
	return sketch.FromRecipe(entry.Recipe, p, device, name, opts...)
}

// Find returns the entries matching every word: a tag, a gain class, an
// instrument or part of a name, case-insensitive. No words returns the whole
// library.
func Find(entries []Entry, words []string) []Entry {
	out := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		if entry.matches(words) {
			out = append(out, entry)
		}
	}
	return out
}

// matches reports whether every word is somewhere in what the entry says about
// itself: its name, its keywords, its tags, its gain class, the sentence saying
// when to reach for it, and the note on where its numbers come from.
func (e Entry) matches(words []string) bool {
	for _, word := range words {
		if e.says(word) == 0 {
			return false
		}
	}
	return true
}

// Get returns the entry with this name, case-insensitively.
func Get(entries []Entry, name string) (Entry, bool) {
	for _, entry := range entries {
		if strings.EqualFold(entry.Name, strings.TrimSpace(name)) {
			return entry, true
		}
	}
	return Entry{}, false
}
