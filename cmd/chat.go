package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/chat"
	"github.com/d-led/guitar-modeler-mcp/internal/configure"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
)

// newChatCmd is a conversation with the configurator: a sentence names the gain,
// the space and the echo, the chat asks for whatever the sentence left out, and
// the last turn is a written preset. The words are matched by a matcher that
// learns from the configurator's vocabulary - nothing is downloaded and no model
// runs, so the command costs the binary nothing.
func newChatCmd() *cobra.Command {
	var flags configureFlags
	var say string
	cmd := &cobra.Command{
		Use:   "chat",
		Short: "Talk a preset into being, sentence by sentence",
		Long: "Say what the tone should be, in the words a player uses, and the chat fills " +
			"the configurator's answers from it: a gain character, a space, an echo, a " +
			"note value, an instrument, a device. Whatever the sentence leaves out is " +
			"asked for, a later sentence changes an earlier answer, and `write` turns the " +
			"conversation into the same report `configure` writes.\n\n" +
			"A word the vocabulary does not know is named, with the nearest answer " +
			"offered beside it, rather than guessed at. Matching is local: character " +
			"n-grams and the vocabulary's own words, weighted by how rare they are in it.",
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return runChat(cmd, flags, say) },
	}
	cmd.Flags().StringVarP(&flags.device, "device", "d", "", "target device: "+configure.OrList(configurableDevices())+", or any model guitar-modeler-mcp device list shows")
	cmd.Flags().StringVarP(&flags.model, "model", "m", "", "device model, where the device has more than one (mooer: GE150)")
	cmd.Flags().StringVar(&flags.instrument, "instrument", "", "instrument: "+configure.OrList(configure.Instruments()))
	cmd.Flags().StringVarP(&flags.gain, "gain", "g", "", "gain character: "+configure.OrList(configure.Gains()))
	cmd.Flags().StringVar(&flags.room, "room", "", "space: no room, small room, plate, hall or big hall")
	cmd.Flags().StringVar(&flags.echo, "echo", "", "echo: no echo, slapback, in tempo or wash")
	cmd.Flags().StringVar(&flags.division, "division", "", "note value for an echo in tempo: quarter note, dotted eighth, eighth note, eighth triplet or sixteenth note")
	cmd.Flags().Float64Var(&flags.tempoBPM, "bpm", 0, "the song's tempo in beats per minute")
	cmd.Flags().StringVarP(&flags.name, "name", "n", "", "preset name (default: the gain and the space)")
	cmd.Flags().StringVarP(&flags.outDir, "out", "o", "", "output directory (default: the current directory)")
	cmd.Flags().StringVar(&flags.amp, "amp", "", "amp model to use instead of the one the gain class picks")
	cmd.Flags().StringVar(&flags.cab, "cab", "", "cabinet model to use instead of the catalog's first")
	cmd.Flags().BoolVar(&flags.irOnly, "ir-only", false, "write only the neutral preset, no device file")
	cmd.Flags().StringVar(&say, "say", "", "understand one sentence, then write the preset it describes")
	return cmd
}

// runChat talks until the conversation is whole, then writes what it describes.
func runChat(cmd *cobra.Command, flags configureFlags, say string) error {
	conversation := chat.NewConversation(chat.DefaultScorer(), chat.Values(), flags.answers())
	out := cmd.ErrOrStderr()
	if say != "" {
		return chatOnce(cmd, flags, conversation, out, say)
	}
	return chatLoop(cmd, flags, conversation, out, os.Stdin)
}

// chatOnce is the version a pipe or a test uses: one sentence, then the preset.
func chatOnce(cmd *cobra.Command, flags configureFlags, conversation *chat.Conversation, out io.Writer, say string) error {
	turn := conversation.Say(say)
	if err := printTurn(out, turn); err != nil {
		return err
	}
	if !turn.Ready {
		return errors.New(chat.QuestionText(turn.Open, turn.Options))
	}
	return writeChatPreset(cmd, flags, turn.Answers)
}

// chatLoop is the console: a line at a time, `write` for the preset, `quit` to
// leave. The prompts go to stderr, so a pipe still receives only the report.
func chatLoop(cmd *cobra.Command, flags configureFlags, conversation *chat.Conversation, out io.Writer, in io.Reader) error {
	if _, err := fmt.Fprintln(out, "say what you want; `write` when it sounds right, `quit` to stop"); err != nil {
		return err
	}
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		done, err := chatLine(cmd, flags, conversation, out, strings.ToLower(strings.TrimSpace(scanner.Text())))
		if err != nil || done {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	state := conversation.State()
	if !state.Ready {
		return fmt.Errorf("stopped before the preset was whole: %s", chat.QuestionText(state.Open, state.Options))
	}
	return writeChatPreset(cmd, flags, state.Answers)
}

// chatLine handles one line and reports whether the conversation is over.
func chatLine(cmd *cobra.Command, flags configureFlags, conversation *chat.Conversation, out io.Writer, line string) (bool, error) {
	switch line {
	case "":
		return false, printTurn(out, conversation.State())
	case "quit", "exit":
		return true, nil
	case "write", "go", "done":
		turn := conversation.State()
		if !turn.Ready {
			return false, printTurn(out, turn)
		}
		return true, writeChatPreset(cmd, flags, turn.Answers)
	}
	return false, printTurn(out, conversation.Say(line))
}

// printTurn is what a person hears after a sentence: what landed, what did not,
// and the next question.
func printTurn(w io.Writer, turn chat.Turn) error {
	for _, line := range turnLines(turn) {
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return nil
}

// turnLines are the lines a turn speaks: the answers it added, the words that did
// not land with the nearest answer offered, and the question still open or the
// word that the preset is whole.
func turnLines(turn chat.Turn) []string {
	var lines []string
	if heard := heardLine(turn.Heard); heard != "" {
		lines = append(lines, heard)
	}
	if missed := missedLine(turn); missed != "" {
		lines = append(lines, missed)
	}
	if turn.Ready {
		return append(lines, "ready: say `write` to make the preset")
	}
	if turn.Open != "" {
		return append(lines, chat.QuestionText(turn.Open, turn.Options))
	}
	return lines
}

// heardLine names the answers one sentence added, or "" when it added none.
func heardLine(matches []chat.Match) string {
	heard := make([]string, 0, len(matches))
	for _, match := range matches {
		heard = append(heard, fmt.Sprintf("%s %s", match.Slot, match.Value))
	}
	if len(heard) == 0 {
		return ""
	}
	return "heard: " + strings.Join(heard, ", ")
}

// missedLine names the words the vocabulary does not know, with the nearest answer
// offered beside them.
func missedLine(turn chat.Turn) string {
	if len(turn.Missed) == 0 {
		return ""
	}
	line := "unknown: " + strings.Join(turn.Missed, ", ")
	if turn.Suggestion != "" {
		line += " - did you mean " + turn.Suggestion + "?"
	}
	return line
}

// writeChatPreset is the configurator's own path, fed from the conversation: the
// same recipe, the same draft, the same report.
func writeChatPreset(cmd *cobra.Command, flags configureFlags, answers configure.Answers) error {
	rec, err := configure.Build(answers)
	if err != nil {
		return err
	}
	catalogDevice, err := sketch.Device(answers.Device, flags.model)
	if err != nil {
		return err
	}
	name := flags.name
	if name == "" {
		name = configure.Name(answers)
	}
	result, err := sketch.FromRecipe(rec, nil, catalogDevice, sketch.Name(flags.name, name),
		sketch.Choices(flags.amp, flags.cab)...)
	if err != nil {
		return err
	}
	return writeDraft(cmd, result, answers.Device, recipeApplyFlags{
		model: flags.model, outDir: flags.outDir, name: flags.name, irOnly: flags.irOnly,
	})
}
