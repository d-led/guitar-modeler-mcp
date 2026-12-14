// Command smarter is the chat's second matcher: the same vocabulary and the same
// conversation as `guitar-modeler-mcp chat`, but words are compared as sentence
// embeddings from a small transformer encoder (all-MiniLM-L6-v2, Apache-2.0)
// rather than as character n-grams. It lives in its own module so the encoder,
// its runtime and its weights never weigh on the light binary.
//
// The first run downloads the model from Hugging Face and converts it into the
// user's cache directory; nothing of it is committed.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/rs/zerolog"

	"github.com/d-led/guitar-modeler-mcp/internal/chainview"
	"github.com/d-led/guitar-modeler-mcp/internal/chat"
	"github.com/d-led/guitar-modeler-mcp/internal/configure"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "smarter:", err)
		os.Exit(1)
	}
}

// options are the flags, named the way `configure` and `chat` name them so a
// person can move between the binaries without relearning the words.
type options struct {
	device, model, out, name, amp, cab string
	gain, room, echo, division         string
	instrument                         string
	bpm                                float64
	irOnly, download                   bool
	say                                string
	models                             string
}

func parseFlags(args []string, out io.Writer) (options, error) {
	flags := flag.NewFlagSet("smarter", flag.ContinueOnError)
	flags.SetOutput(out)
	var o options
	flags.StringVar(&o.device, "device", "", "target device (guitar-modeler-mcp device list)")
	flags.StringVar(&o.model, "model", "", "device model, where the device has more than one")
	flags.StringVar(&o.out, "out", ".", "output directory")
	flags.StringVar(&o.name, "name", "", "preset name (default: the gain and the space)")
	flags.StringVar(&o.amp, "amp", "", "amp model to use instead of the one the gain class picks")
	flags.StringVar(&o.cab, "cab", "", "cabinet model to use instead of the one the draft picks")
	flags.StringVar(&o.gain, "gain", "", "gain character: "+configure.OrList(configure.Gains()))
	flags.StringVar(&o.room, "room", "", "space: no room, small room, plate, hall or big hall")
	flags.StringVar(&o.echo, "echo", "", "echo: no echo, slapback, in tempo or wash")
	flags.StringVar(&o.division, "division", "", "note value for an echo in tempo")
	flags.StringVar(&o.instrument, "instrument", "", "instrument: "+configure.OrList(configure.Instruments()))
	flags.Float64Var(&o.bpm, "bpm", 0, "the song's tempo in beats per minute")
	flags.BoolVar(&o.irOnly, "ir-only", false, "write only the neutral preset, no device file")
	flags.StringVar(&o.say, "say", "", "understand one sentence, then write the preset")
	flags.BoolVar(&o.download, "download", false, "fetch and convert the encoder, then exit")
	flags.StringVar(&o.models, "models", DefaultModelsDir(), "directory for the encoder (downloaded on first run)")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	return o, nil
}

func (o options) answers() configure.Answers {
	return configure.Answers{
		Device: o.device, Instrument: o.instrument, Gain: o.gain, Room: o.room,
		Echo: o.echo, Division: o.division, TempoBPM: o.bpm, Name: o.name,
	}
}

// run is the binary with its streams passed in, so an integration test can talk to
// it the way a pipe does.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	// The encoder's loader logs every download at debug level; a chat only needs
	// to hear what went wrong.
	zerolog.SetGlobalLevel(zerolog.WarnLevel)
	o, err := parseFlags(args, stderr)
	if err != nil {
		return err
	}
	if o.download {
		return downloadEncoder(o.models, stderr)
	}
	scorer, err := NewEmbeddingScorer(chat.Values(), o.models)
	if err != nil {
		return err
	}
	conversation := chat.NewConversation(scorer, chat.Values(), o.answers())

	if o.say != "" {
		turn := conversation.Say(o.say)
		if err := chat.WriteLines(stderr, turn.Lines()); err != nil {
			return err
		}
		if !turn.Ready {
			return errors.New(chat.QuestionText(turn.Open, turn.Options))
		}
		return writePreset(o, turn.Answers, stdout, stderr)
	}

	answers, written, err := chat.RunConsole(conversation, stdin, stderr)
	if err != nil || !written {
		return err
	}
	return writePreset(o, answers, stdout, stderr)
}

// downloadEncoder is the encoder's load without a conversation: the model is
// fetched and converted if the directory does not hold it yet, and a directory
// that already does costs no network work. The build script calls it, so a
// checked-out tree is ready to chat offline.
func downloadEncoder(modelsDir string, stderr io.Writer) error {
	if _, err := LoadEncoder(modelsDir); err != nil {
		return err
	}
	_, err := fmt.Fprintf(stderr, "encoder ready in %s\n", modelsDir)
	return err
}

// writePreset is the configurator's path, fed from the conversation: build the
// recipe, draft it for the device, write it, and say where it went beside drawing
// the chain.
func writePreset(o options, answers configure.Answers, stdout, stderr io.Writer) error {
	result, err := configure.Draft(answers, o.model, o.name, sketch.Choices(o.amp, o.cab)...)
	if err != nil {
		return err
	}
	written, err := sketch.Write(result, o.out, answers.Device, o.model, o.irOnly)
	if err != nil {
		return err
	}
	if err := chainview.Report(stderr, written, result.Preset, chainview.Width(stderr)); err != nil {
		return err
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(written)
}
