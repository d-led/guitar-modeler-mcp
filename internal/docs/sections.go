package docs

import (
	"strings"
)

// Section is one `##` chapter of the guide, addressable on its own. The whole
// guide is about 83 kB, which is four times what a caller should spend to learn
// one rule, so it is served the way a skill is: a short core with an index, and
// one chapter on request.
type Section struct {
	// ID is the address a caller passes to get_guide, e.g. "audio-analysis".
	ID string
	// Title is the chapter's own heading, without the hashes.
	Title string
	// Body is the chapter with its heading, ready to return.
	Body string
}

var (
	preamble, sections = parseGuide(agentGuide)
	byID               = indexSections(sections)
)

// Core is the guide's opening minus its chapters, plus an index naming every
// chapter: what an agent needs to know which one to ask for next.
func Core() string {
	var index strings.Builder
	index.WriteString(preamble)
	index.WriteString("\n## Topics\n\n")
	index.WriteString("The rest of this guide is served one chapter at a time: call get_guide with a\n")
	index.WriteString("`topic` from this list.\n\n")
	for _, section := range sections {
		index.WriteString("- `" + section.ID + "` — " + section.Title + "\n")
	}
	return index.String()
}

// Topic returns one chapter by its ID.
func Topic(id string) (string, bool) {
	section, found := byID[id]
	if !found {
		return "", false
	}
	return section.Body, true
}

// Topics lists the chapter IDs in guide order.
func Topics() []string {
	ids := make([]string, len(sections))
	for i, section := range sections {
		ids[i] = section.ID
	}
	return ids
}

// parseGuide separates the guide into its opening and its chapters.
func parseGuide(text string) (string, []Section) {
	var opening []string
	var chapters []Section
	var current *Section
	var body []string
	flush := func() {
		if current == nil {
			return
		}
		current.Body = strings.Join(body, "\n")
		chapters = append(chapters, *current)
	}
	for _, line := range strings.Split(text, "\n") {
		title, isChapter := strings.CutPrefix(line, "## ")
		if !isChapter {
			if current == nil {
				opening = append(opening, line)
			} else {
				body = append(body, line)
			}
			continue
		}
		flush()
		current = &Section{ID: slug(title), Title: title}
		body = []string{line}
	}
	flush()
	return strings.Join(opening, "\n"), chapters
}

// slug turns a chapter title into the address a caller passes.
func slug(title string) string {
	var builder strings.Builder
	dash := false
	for _, char := range strings.ToLower(title) {
		switch {
		case (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9'):
			builder.WriteRune(char)
			dash = false
		case !dash && builder.Len() > 0:
			builder.WriteRune('-')
			dash = true
		}
	}
	return strings.TrimSuffix(builder.String(), "-")
}

func indexSections(sections []Section) map[string]Section {
	index := make(map[string]Section, len(sections))
	for _, section := range sections {
		index[section.ID] = section
	}
	return index
}
