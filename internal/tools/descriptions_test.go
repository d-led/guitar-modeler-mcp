package tools

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
)

// The interface is what an agent reads: a description that grows without bound
// costs context on every call, and one that drifts from the profile it describes
// costs a wrong conclusion. Both are held here.
const (
	// maxDescriptionBytes bounds one tool description. analyze_audio is the
	// entry point and the longest, at about 2.3 kB; the budget leaves it room for
	// one clarification without inviting an essay.
	maxDescriptionBytes = 2600
	// maxSurfaceBytes bounds every description together: the whole tools/list
	// payload is read by a client on connect.
	maxSurfaceBytes = 22000
	// minSharedSentence is the length above which a sentence repeated by two
	// tools is copy-paste drift rather than coincidence.
	minSharedSentence = 60
)

func TestTheToolSurfaceStaysWithinItsBudget(t *testing.T) {
	total := 0
	for _, tool := range newIntegrationServer(t).Tools() {
		size := len(tool.Description)
		total += size
		if size > maxDescriptionBytes {
			t.Fatalf("%s description is %d bytes, over the %d budget: say it in fewer words or in get_guide",
				tool.Name, size, maxDescriptionBytes)
		}
	}
	if total > maxSurfaceBytes {
		t.Fatalf("descriptions total %d bytes, over the %d budget", total, maxSurfaceBytes)
	}
}

func TestNoTwoToolsCopyTheSameSentence(t *testing.T) {
	seen := map[string]string{}
	for _, tool := range newIntegrationServer(t).Tools() {
		for _, sentence := range sentencesOf(tool.Description) {
			if len(sentence) < minSharedSentence {
				continue
			}
			if other, duplicated := seen[sentence]; duplicated {
				t.Fatalf("%s and %s share a sentence, so one of them should point at the other: %q",
					other, tool.Name, sentence)
			}
			seen[sentence] = tool.Name
		}
	}
}

func TestTheAnalyzeDescriptionNamesEveryEffectItReports(t *testing.T) {
	description := descriptionOf(t, "analyze_audio")
	for _, name := range audio.FeatureNames() {
		field, isEffect := strings.CutPrefix(name, "fx.")
		if !isEffect {
			continue
		}
		if !strings.Contains(description, field) {
			t.Fatalf("analyze_audio reports fx.%s but its description never names it, so a caller cannot read it",
				field)
		}
	}
	if !strings.Contains(description, "unmeasured") {
		t.Fatal("analyze_audio does not mention fx.unmeasured: an unmeasured effect would read as an absent one")
	}
}

// sentencesOf splits a description into sentences long enough to compare.
func sentencesOf(description string) []string {
	trimmed := strings.ReplaceAll(description, "\n", " ")
	parts := strings.Split(trimmed, ". ")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func descriptionOf(t *testing.T, name string) string {
	t.Helper()
	for _, tool := range newIntegrationServer(t).Tools() {
		if tool.Name == name {
			return tool.Description
		}
	}
	t.Fatalf("tool %q is not registered", name)
	return ""
}
