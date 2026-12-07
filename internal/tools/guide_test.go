package tools

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/docs"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
)

func TestTheBriefIsWhatTheServerTellsAnAgentOnConnect(t *testing.T) {
	brief, err := guideText("", depthBrief)
	if err != nil {
		t.Fatal(err)
	}
	if brief != mcp.ServerInstructions {
		t.Fatal("brief guide and the connect briefing have drifted apart: one of them is now lying about the rules")
	}
}

func TestTheCoreListsEveryChapterItCanServe(t *testing.T) {
	core, err := guideText("", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range docs.Topics() {
		if !strings.Contains(core, "`"+id+"`") {
			t.Fatalf("core index does not name the chapter %q, so a caller cannot ask for it", id)
		}
	}
}

func TestAChapterIsServedOnItsOwn(t *testing.T) {
	chapter, err := guideText("audio-analysis-tone-profiles", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(chapter, "## Audio analysis") {
		t.Fatalf("chapter starts with %q, want its own heading", chapter[:40])
	}
	if strings.Contains(chapter, "# guitar-modeler-mcp — agent guide") {
		t.Fatal("a chapter came back with the whole guide's opening attached")
	}
}

func TestTheFullDepthHasEverythingTheChaptersHave(t *testing.T) {
	full, err := guideText("", depthFull)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range docs.Topics() {
		chapter, _ := docs.Topic(id)
		if !strings.Contains(full, chapter) {
			t.Fatalf("the full guide is missing chapter %q", id)
		}
	}
}

func TestAnUnknownDepthOrTopicIsRefused(t *testing.T) {
	if _, err := guideText("", "medium"); err == nil {
		t.Fatal("an unknown depth was accepted; the three depths are brief, core and full")
	}
	if _, err := guideText("nope", ""); err == nil {
		t.Fatal("an unknown topic was accepted")
	}
}
