package recipes

import (
	"sort"
	"strings"
)

// What one word is worth, by where the entry answers it. A name is what a person
// who already knows the recipe types, so it outranks a keyword; a keyword is what
// a person with an idea types, so it outranks a tag; a note is provenance prose,
// so a word found only there keeps an entry in the answer without pushing it to
// the top.
const (
	scoreName    = 8
	scoreKeyword = 6
	scoreTag     = 4
	scoreClass   = 3
	scoreWhen    = 2
	scoreNote    = 1
)

// Found is what a search answered: the recipes that fit the words, best first,
// and the words no recipe knows.
type Found struct {
	Matches []Match `json:"matches"`
	// Missed names the words the shelf could not answer, so a person hears which
	// part of their idea it has never had rather than believing the shelf is empty.
	Missed []string `json:"missed,omitempty"`
}

// Match is one recipe a search found, with why it answered: the words it placed
// and what it scored.
type Match struct {
	Name      string   `json:"name"`
	GainClass string   `json:"gain_class"`
	When      string   `json:"when,omitempty"`
	Tags      []string `json:"tags,omitempty"`
	Score     int      `json:"score"`
	// Matched are the words of the search this recipe answered.
	Matched []string `json:"matched"`
}

// Search answers an idea: the words a person types when they do not know what the
// shelf calls it, or do not know whether it has it at all. A word counts wherever
// the entry says it and counts more where it says it more specifically, so the
// recipe named after the thing comes before one whose note mentions it in passing.
// Words the shelf cannot answer are named rather than silently dropped. No words
// returns the whole shelf, in name order.
func Search(entries []Entry, words []string) Found {
	asked := normalisedWords(words)
	answered := make([]bool, len(asked))
	found := Found{Matches: make([]Match, 0, len(entries))}
	for _, entry := range entries {
		score, matched := entry.answers(asked, answered)
		if len(asked) > 0 && score == 0 {
			continue
		}
		found.Matches = append(found.Matches, Match{
			Name:      entry.Name,
			GainClass: entry.Recipe.GainClass,
			When:      entry.When,
			Tags:      entry.Tags,
			Score:     score,
			Matched:   matched,
		})
	}
	sort.SliceStable(found.Matches, func(i, j int) bool {
		if found.Matches[i].Score != found.Matches[j].Score {
			return found.Matches[i].Score > found.Matches[j].Score
		}
		return found.Matches[i].Name < found.Matches[j].Name
	})
	for i, word := range asked {
		if !answered[i] {
			found.Missed = append(found.Missed, word)
		}
	}
	return found
}

// answers is what the entry scores for the words, noting which of them something
// on the shelf answered at all.
func (e Entry) answers(asked []string, answered []bool) (int, []string) {
	score := 0
	matched := make([]string, 0, len(asked))
	for i, word := range asked {
		worth := e.says(word)
		if worth == 0 {
			continue
		}
		answered[i] = true
		score += worth
		matched = append(matched, word)
	}
	return score, matched
}

// says is how strongly the entry answers one word, and 0 when it does not answer
// it at all. It is the one place that decides what a recipe says about itself.
func (e Entry) says(word string) int {
	wanted := tokens(word)
	if len(wanted) == 0 {
		return 0
	}
	switch {
	case answered(e.Name, wanted):
		return scoreName
	case anyAnswered(e.Keywords, wanted):
		return scoreKeyword
	case anyAnswered(e.Tags, wanted):
		return scoreTag
	case answered(e.Recipe.GainClass, wanted) || answered(e.Recipe.Instrument, wanted):
		return scoreClass
	case answered(e.When, wanted):
		return scoreWhen
	case answered(e.Note, wanted):
		return scoreNote
	}
	return 0
}

// answered reports whether every word of the query starts a word of the text, so
// "ping" finds "ping pong" and "Ping-Pong Delay" and does not find "damping",
// and "slap" still finds "slapback". A query word is compared as the words it is
// made of, so "ping-pong" and "ping pong" are the same search.
func answered(text string, wanted []string) bool {
	haystack := tokens(text)
	for _, word := range wanted {
		if !anyPrefixed(haystack, word) {
			return false
		}
	}
	return true
}

func anyAnswered(texts []string, wanted []string) bool {
	for _, text := range texts {
		if answered(text, wanted) {
			return true
		}
	}
	return false
}

// anyPrefixed reports whether one of the words starts with the one searched for.
func anyPrefixed(haystack []string, word string) bool {
	for _, candidate := range haystack {
		if strings.HasPrefix(candidate, word) {
			return true
		}
	}
	return false
}

// tokens is what a search compares: the words of a text, lowercased and split on
// anything that is not a letter or a digit, so "Ping-Pong" is two words.
func tokens(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), isNotWord)
}

// isWordRune is the alphabet a search compares in: letters and digits, lowercased.
func isWordRune(r rune) bool { return r >= 'a' && r <= 'z' || r >= '0' && r <= '9' }

// isNotWord is what splits a text into the words a search compares.
func isNotWord(r rune) bool { return !isWordRune(r) }

// normalisedWords is the search as it is compared: trimmed, lowercased, with the
// empty words dropped and each word kept once.
func normalisedWords(words []string) []string {
	out := make([]string, 0, len(words))
	seen := map[string]bool{}
	for _, word := range words {
		w := strings.ToLower(strings.TrimSpace(word))
		if w == "" || seen[w] {
			continue
		}
		seen[w] = true
		out = append(out, w)
	}
	return out
}
