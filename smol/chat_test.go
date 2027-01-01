package smol

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/chainview"
	"github.com/d-led/guitar-modeler-mcp/internal/chat"
	"github.com/d-led/guitar-modeler-mcp/internal/configure"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
)

// TestALanguageModelPlaysThePlayer is the opt-in chat test: the small model is
// told the tone a player would ask for and writes it back in proper English,
// and the chat hears every answer the sentence names. The preset it writes is
// the one that was asked for.
func TestALanguageModelPlaysThePlayer(t *testing.T) {
	model, tk := loadModel(t)

	sentence := say(t, model, tk, toneWishTurns...)
	t.Logf("the model said: %q", sentence)

	conversation := chat.NewConversation(chat.DefaultScorer(), chat.Values(), configure.Answers{})
	turn := conversation.Say(sentence)
	if !turn.Ready {
		t.Fatalf("after %q the chat still asks %q", sentence, chat.QuestionText(turn.Open, turn.Options))
	}

	heard := turn.Answers
	got := []string{heard.Gain, heard.Room, heard.Echo, heard.Device}
	want := []string{"crunch", "plate", "slapback", "ge200"}
	if !slices.Equal(got, want) {
		t.Fatalf("the chat heard gain, space, echo and device %v, want %v (heard %+v)", got, want, turn.Heard)
	}

	result, written := writePreset(t, heard, t.TempDir())
	if written.Device != "Mooer GE200" {
		t.Errorf("the preset is for %q, want the GE200 the sentence named", written.Device)
	}
	if filepath.Ext(written.DeviceFile) != ".mo" {
		t.Errorf("device file = %q, want the GE200's own .mo", written.DeviceFile)
	}
	if _, err := os.Stat(written.DeviceFile); err != nil {
		t.Errorf("the preset the chat promised: %v", err)
	}
	if chain := chainview.Mermaid(result.Preset); !strings.Contains(chain, "J800") {
		t.Errorf("the tone the crunch gain picked has no crunch amp in the chain:\n%s", chain)
	}
}

// writePreset drafts the answers the chat heard and writes them the way the
// chat's `write` does.
func writePreset(t *testing.T, answers configure.Answers, dir string) (sketch.Result, sketch.Written) {
	t.Helper()
	result, err := configure.Draft(answers, "", "")
	if err != nil {
		t.Fatalf("draft the tone: %v", err)
	}
	written, err := sketch.Write(result, dir, answers.Device, "", false)
	if err != nil {
		t.Fatalf("write the preset: %v", err)
	}
	return result, written
}
