package smol

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/cmd"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
)

// toneWishTurns is the conversation the model is asked to answer: the tone a
// player would ask for, said as a wish the model writes back in its own words.
var toneWishTurns = []Turn{
	{Role: "system", Content: "You are a guitarist. Describe the guitar tone you want in one short sentence."},
	{Role: "user", Content: "I want a crunch tone with a plate reverb and a slapback delay for the Mooer GE200. Describe it in one short English sentence."},
}

// TestALanguageModelPlaysThePlayer walks one tone from a sentence a real
// language model wrote to the presets this tool writes for other modelers:
//
//	the model writes the wish in English
//	chat --say <sentence>            -> the GE200's own .mo
//	mooer_detect of that .mo (MCP)   -> the model the file says it is
//	map_preset of that .mo (MCP)     -> a Gigboard .rig
//	rig_decode of that .rig (MCP)    -> the crunch amp carried over
func TestALanguageModelPlaysThePlayer(t *testing.T) {
	model, tk := loadModel(t)

	sentence := say(t, model, tk, toneWishTurns...)
	t.Logf("the model said: %q", sentence)

	written, console := runChat(t, sentence)
	requireContains(t, console,
		"heard: ", "gain crunch", "space plate", "echo slapback", "device ge200",
		`wrote "`, "chain:", "J800")

	server := newMCP(t)

	requireContains(t, toolCall(t, server, "mooer_detect", map[string]any{
		"preset_file": written.DeviceFile,
	}), `"model": "ge200"`)

	rig := mapOntoTheGigboard(t, server, written.DeviceFile)
	requireContains(t, toolCall(t, server, "rig_decode", map[string]any{
		"rig_file": rig,
	}), "82 Lead 800")
}

// runChat hands a sentence to `chat` the way a person would, keeps the console's
// words, and returns the preset it wrote.
func runChat(t *testing.T, sentence string) (sketch.Written, string) {
	t.Helper()
	stdout, stderr, err := runCLI("chat", "--say", sentence, "--out", t.TempDir())
	if err != nil {
		t.Fatalf("the chat refused %q: %v\n%s", sentence, err, stderr)
	}

	var written sketch.Written
	if err := json.Unmarshal([]byte(stdout), &written); err != nil {
		t.Fatalf("the report is not the written preset: %v\n%s", err, stdout)
	}
	if written.Device != "Mooer GE200" {
		t.Errorf("the preset is for %q, want the GE200 the sentence named", written.Device)
	}
	if filepath.Ext(written.DeviceFile) != ".mo" {
		t.Errorf("device file = %q, want the GE200's own .mo", written.DeviceFile)
	}
	if _, err := os.Stat(written.DeviceFile); err != nil {
		t.Errorf("the preset the chat promised: %v", err)
	}
	return written, stderr
}

// mapOntoTheGigboard has the MCP carry the chat's GE200 preset onto the
// Gigboard, and returns the .rig it wrote.
func mapOntoTheGigboard(t *testing.T, server *mcp.Server, preset string) string {
	t.Helper()
	dir := t.TempDir()
	mapped := toolCall(t, server, "map_preset", map[string]any{
		"input_file": preset,
		"output_dir": dir,
	})
	requireContains(t, mapped, "Mapped ge200 -> gigboard")
	return fileIn(t, dir, "*.rig")
}

// runCLI runs a command the way a person at a terminal would: the report comes
// back on stdout and the console's words on stderr.
func runCLI(args ...string) (stdout, stderr string, err error) {
	var out, errOut bytes.Buffer
	root := cmd.Root()
	root.SetOut(&out)
	root.SetErr(&errOut)
	root.SetArgs(args)
	err = root.Execute()
	return out.String(), errOut.String(), err
}

// newMCP is the server an agent talks to, every tool registered and the per-call
// log left silent.
func newMCP(t *testing.T) *mcp.Server {
	t.Helper()
	server, err := cmd.NewServer()
	if err != nil {
		t.Fatalf("the MCP server: %v", err)
	}
	server.Log = nil
	return server
}

// toolCall asks the server one tool over its stdio transport, the way an agent
// does, and returns the text the tool answered with.
func toolCall(t *testing.T, server *mcp.Server, name string, args map[string]any) string {
	t.Helper()
	request, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params":  map[string]any{"name": name, "arguments": args},
	})
	if err != nil {
		t.Fatalf("the request for %s: %v", name, err)
	}

	var answer bytes.Buffer
	if err := server.Run(context.Background(), bytes.NewReader(append(request, '\n')), &answer); err != nil {
		t.Fatalf("%s: %v", name, err)
	}

	var response struct {
		Result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(answer.Bytes(), &response); err != nil {
		t.Fatalf("%s answered neither JSON-RPC nor a tool result: %v\n%s", name, err, answer.String())
	}
	if response.Error != nil {
		t.Fatalf("%s: %s", name, response.Error.Message)
	}
	if len(response.Result.Content) == 0 {
		t.Fatalf("%s answered nothing", name)
	}
	if response.Result.IsError {
		t.Fatalf("%s refused: %s", name, response.Result.Content[0].Text)
	}
	return response.Result.Content[0].Text
}

// requireContains fails unless the text says every one of the wants.
func requireContains(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("the text does not say %q:\n%s", want, text)
		}
	}
}

// fileIn is the one file in dir matching pattern.
func fileIn(t *testing.T, dir, pattern string) string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil || len(matches) != 1 {
		t.Fatalf("want one %s in %s, got %v (%v)", pattern, dir, matches, err)
	}
	return matches[0]
}
