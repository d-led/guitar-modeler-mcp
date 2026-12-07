package docs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The guide is served on demand by get_guide, so it costs a caller's context
// only when it is called - but it should not quietly grow into a book, and it
// must not cite files that have moved. Both are held here, because neither shows
// up as a compile error.
const (
	// maxGuideBytes bounds the whole guide. It is about 83 kB of signal-chain,
	// placement and per-field material today.
	maxGuideBytes = 90000
	// maxCoreBytes bounds the default get_guide response: the opening plus the
	// chapter index, about 18 kB today.
	maxCoreBytes = 20000
	// maxChapterBytes bounds one chapter, which is read on request; the longest,
	// the audio analysis, is about 19 kB.
	maxChapterBytes = 22000
	// repoRoot is the module root from this package.
	repoRoot = "../.."
)

func TestTheGuideCitesOnlyFilesThatExist(t *testing.T) {
	for _, token := range backticked(Guide()) {
		if !looksLikeRepoPath(token) {
			continue
		}
		if _, err := os.Stat(filepath.Join(repoRoot, token)); err != nil {
			t.Fatalf("the guide cites %q, which is not in the repository: fix the path or drop the claim",
				token)
		}
	}
}

func TestTheGuideStaysWithinItsBudget(t *testing.T) {
	if size := len(Guide()); size > maxGuideBytes {
		t.Fatalf("the guide is %d bytes, over the %d budget: move the settled material to the docs/ "+
			"pages and keep the guide to what an agent needs while designing", size, maxGuideBytes)
	}
}

func TestTheCoreStaysASummary(t *testing.T) {
	if size := len(Core()); size > maxCoreBytes {
		t.Fatalf("the core guide is %d bytes, over the %d budget: it is the opening and an index, "+
			"and every chapter is a call away", size, maxCoreBytes)
	}
}

func TestNoChapterIsLongerThanASitting(t *testing.T) {
	for _, section := range sections {
		if size := len(section.Body); size > maxChapterBytes {
			t.Fatalf("chapter %q is %d bytes, over the %d budget: split it", section.ID, size, maxChapterBytes)
		}
	}
}

func TestTheChaptersLoseNothingFromTheFullGuide(t *testing.T) {
	total := len(preamble)
	for _, section := range sections {
		total += len(section.Body)
	}
	if lost := total - len(Guide()); lost < -len(sections) || lost > 0 {
		t.Fatalf("the opening and chapters cover %d bytes of the %d-byte guide: the split is dropping text",
			total, len(Guide()))
	}
}

// backticked returns the contents of every `code span` in the text.
func backticked(text string) []string {
	return strings.Split(text, "`")[1:]
}

// looksLikeRepoPath is true for a code span that names a file in this
// repository, and false for a flag, a device parameter or a file extension.
func looksLikeRepoPath(token string) bool {
	if strings.HasPrefix(token, ".") || strings.HasPrefix(token, "/") || !strings.Contains(token, "/") {
		return false
	}
	for _, suffix := range []string{".go", ".sh", ".md", ".thrl6p", ".tsl", ".rig", ".prst"} {
		if strings.HasSuffix(token, suffix) {
			return true
		}
	}
	for _, prefix := range []string{"internal/", "cmd/", "scripts/", "docs/"} {
		if strings.HasPrefix(token, prefix) {
			return true
		}
	}
	return false
}
