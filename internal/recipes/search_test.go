package recipes

import (
	"encoding/json"
	"io/fs"
	"strings"
	"testing"
)

// Someone with an idea types it in their own words: what the effect does, the
// name they remember, the sound they have in mind. The shelf answers best first.
func TestASearchFindsARecipeFromAnIdea(t *testing.T) {
	entries := shelf(t)

	for _, tc := range []struct {
		idea string
		want string
	}{
		{"ping pong", "Panning Delays"},
		{"delays that bounce", "Panning Delays"},
		{"dotted eighth", "Dotted Eighth"},
		{"slapback", "Rockabilly Slapback"},
		{"swell", "Ambient Swell"},
		{"funk", "Clean Platform"},
	} {
		found := Search(entries, strings.Fields(tc.idea))
		if len(found.Matches) == 0 {
			t.Fatalf("search %q found nothing, want %q", tc.idea, tc.want)
		}
		if got := found.Matches[0].Name; got != tc.want {
			t.Fatalf("search %q answered %q first, want %q", tc.idea, got, tc.want)
		}
	}
}

// An idea can name something the shelf has never heard of; the search still
// answers with what it does know and names the word it could not use, so the
// person can look elsewhere instead of believing the shelf is empty.
func TestASearchNamesTheWordTheShelfDoesNotKnow(t *testing.T) {
	found := Search(shelf(t), []string{"ping", "pong", "shimmer"})

	if len(found.Matches) == 0 {
		t.Fatal("a search with one unknown word found nothing, want what the known words fit")
	}
	if len(found.Missed) != 1 || found.Missed[0] != "shimmer" {
		t.Fatalf("missed = %v, want the one word no entry answers", found.Missed)
	}
}

// The recipe's own name outranks a word that happens to appear in a note, so a
// person who knows what it is called gets it first.
func TestANameOutranksAWordInANote(t *testing.T) {
	found := Search(shelf(t), []string{"lead"})

	if found.Matches[0].Name != "High Gain Lead" {
		t.Fatalf("search lead answered %q first, want the recipe called Lead", found.Matches[0].Name)
	}
	if len(found.Matches[0].Matched) == 0 {
		t.Fatal("a match does not say which word it answered")
	}
}

// A recipe is only findable by what it says about itself, so each one has to
// answer every keyword it gives - otherwise the word it was contributed with
// searches for nothing.
func TestEveryRecipeAnswersTheKeywordsItGives(t *testing.T) {
	entries := shelf(t)

	for _, entry := range entries {
		if len(entry.Keywords) == 0 {
			t.Errorf("%q gives no keyword: nobody can find it by an idea", entry.Name)
		}
		if strings.TrimSpace(entry.When) == "" {
			t.Errorf("%q does not say when to reach for it", entry.Name)
		}
		for _, keyword := range entry.Keywords {
			if !foundHas(Search(entries, strings.Fields(keyword)), entry.Name) {
				t.Errorf("%q is not found by its own keyword %q", entry.Name, keyword)
			}
		}
	}
}

// Two files that name the same recipe would silently drop one when they merge,
// so the shipped files are held apart: a contribution adds a name, not a clash.
func TestTwoShippedFilesDoNotNameTheSameRecipe(t *testing.T) {
	seen := map[string]string{}
	for _, file := range shippedFiles(t) {
		for _, entry := range file.entries {
			key := strings.ToLower(entry.Name)
			if other, clash := seen[key]; clash {
				t.Errorf("%q is in both %s and %s", entry.Name, other, file.name)
			}
			seen[key] = file.name
		}
	}
}

// shippedFile is one file of the library folder, read on its own so a clash
// between two of them can be seen.
type shippedFile struct {
	name    string
	entries []Entry
}

func shippedFiles(t *testing.T) []shippedFile {
	t.Helper()
	names, err := fs.Glob(libraryFS, "data/*.json")
	if err != nil || len(names) == 0 {
		t.Fatalf("the library folder holds no recipe file: %v", err)
	}
	var files []shippedFile
	for _, name := range names {
		content, err := fs.ReadFile(libraryFS, name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		var entries []Entry
		if err := json.Unmarshal(content, &entries); err != nil {
			t.Fatalf("%s is not a library: %v", name, err)
		}
		files = append(files, shippedFile{name: name, entries: entries})
	}
	return files
}

func shelf(t *testing.T) []Entry {
	t.Helper()
	entries, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return entries
}

func foundHas(found Found, name string) bool {
	for _, match := range found.Matches {
		if match.Name == name {
			return true
		}
	}
	return false
}
