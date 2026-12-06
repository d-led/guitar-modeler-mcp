package docs

import (
	"strings"
	"testing"
)

func TestTheAgentGuideShipsInsideTheBinary(t *testing.T) {
	// given the embedded guide
	guide := Guide()

	// then it is the real text, not an empty placeholder
	if len(guide) < 1000 || !strings.Contains(guide, "map_preset") {
		t.Fatalf("guide is %d bytes and looks empty or wrong", len(guide))
	}
}
