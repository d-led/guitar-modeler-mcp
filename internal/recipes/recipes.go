// Package recipes is the library of starting points: tones written down, named
// and tagged, so a person can pick one by what it is for instead of describing a
// sound from nothing.
//
// The content is ours. Every parameter was dialled here, on our own takes or on
// the published quick-reference sheets cited in an entry's note - never copied
// from someone else's preset collection.
package recipes

import (
	_ "embed"
	"encoding/json"
	"fmt"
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
	// Note says where the numbers come from.
	Note string `json:"note"`
	// Recipe is the device-neutral tone.
	Recipe recipe.Recipe `json:"recipe"`
}

//go:embed data/library.json
var rawLibrary []byte

// Load reads the library this build ships, refusing an entry it cannot trust.
func Load() ([]Entry, error) {
	var entries []Entry
	if err := json.Unmarshal(rawLibrary, &entries); err != nil {
		return nil, fmt.Errorf("recipes: parse the shipped library: %w", err)
	}
	for i, entry := range entries {
		if err := entry.validate(); err != nil {
			return nil, fmt.Errorf("recipes: entry %d: %w", i, err)
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries, nil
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
func Draft(entry Entry, p *audio.Profile, device, name string) (sketch.Result, error) {
	if strings.TrimSpace(name) == "" {
		name = entry.Name
	}
	return sketch.FromRecipe(entry.Recipe, p, device, name)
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

// matches reports whether every word is somewhere in the entry's name, tags,
// gain class or instrument.
func (e Entry) matches(words []string) bool {
	haystack := strings.ToLower(strings.Join(append([]string{
		e.Name, e.Note, e.Recipe.GainClass, e.Recipe.Instrument,
	}, e.Tags...), " "))
	for _, word := range words {
		if !strings.Contains(haystack, strings.ToLower(strings.TrimSpace(word))) {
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
