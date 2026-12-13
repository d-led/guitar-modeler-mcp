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
	"os"

	"github.com/rs/zerolog"

	"github.com/d-led/guitar-modeler-mcp/internal/chat"
	"github.com/d-led/guitar-modeler-mcp/internal/configure"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
)

func main() {
	if err := run(); err != nil {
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
	irOnly                             bool
	say                                string
	models                             string
}

func parseFlags() options {
	var o options
	flag.StringVar(&o.device, "device", "", "target device (guitar-modeler-mcp device list)")
	flag.StringVar(&o.model, "model", "", "device model, where the device has more than one")
	flag.StringVar(&o.out, "out", ".", "output directory")
	flag.StringVar(&o.name, "name", "", "preset name (default: the gain and the space)")
	flag.StringVar(&o.amp, "amp", "", "amp model to use instead of the one the gain class picks")
	flag.StringVar(&o.cab, "cab", "", "cabinet model to use instead of the catalog's first")
	flag.StringVar(&o.gain, "gain", "", "gain character: "+configure.OrList(configure.Gains()))
	flag.StringVar(&o.room, "room", "", "space: no room, small room, plate, hall or big hall")
	flag.StringVar(&o.echo, "echo", "", "echo: no echo, slapback, in tempo or wash")
	flag.StringVar(&o.division, "division", "", "note value for an echo in tempo")
	flag.StringVar(&o.instrument, "instrument", "", "instrument: "+configure.OrList(configure.Instruments()))
	flag.Float64Var(&o.bpm, "bpm", 0, "the song's tempo in beats per minute")
	flag.BoolVar(&o.irOnly, "ir-only", false, "write only the neutral preset, no device file")
	flag.StringVar(&o.say, "say", "", "understand one sentence, then write the preset")
	flag.StringVar(&o.models, "models", DefaultModelsDir(), "directory for the encoder (downloaded on first run)")
	flag.Parse()
	return o
}

func (o options) answers() configure.Answers {
	return configure.Answers{
		Device: o.device, Instrument: o.instrument, Gain: o.gain, Room: o.room,
		Echo: o.echo, Division: o.division, TempoBPM: o.bpm, Name: o.name,
	}
}

func run() error {
	// The encoder's loader logs every download at debug level; a chat only needs
	// to hear what went wrong.
	zerolog.SetGlobalLevel(zerolog.WarnLevel)
	o := parseFlags()
	scorer, err := NewEmbeddingScorer(chat.Values(), o.models)
	if err != nil {
		return err
	}
	conversation := chat.NewConversation(scorer, chat.Values(), o.answers())

	if o.say != "" {
		turn := conversation.Say(o.say)
		if err := chat.WriteLines(os.Stderr, turn.Lines()); err != nil {
			return err
		}
		if !turn.Ready {
			return errors.New(chat.QuestionText(turn.Open, turn.Options))
		}
		return writePreset(o, turn.Answers)
	}

	answers, written, err := chat.RunConsole(conversation, os.Stdin, os.Stderr)
	if err != nil || !written {
		return err
	}
	return writePreset(o, answers)
}

// writePreset is the configurator's path, fed from the conversation: build the
// recipe, draft it for the device, write it and report what landed.
func writePreset(o options, answers configure.Answers) error {
	result, err := configure.Draft(answers, o.model, o.name, sketch.Choices(o.amp, o.cab)...)
	if err != nil {
		return err
	}
	written, err := sketch.Write(result, o.out, answers.Device, o.model, o.irOnly)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(written)
}
