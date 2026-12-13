package cmd

import (
	"errors"
	"io"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/chainview"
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
			"n-grams and the vocabulary's own words, weighted by how rare they are in it. " +
			"In the console, `help` lists every word it hears beside the answer it fills, " +
			"`write` makes the preset and `quit` stops.",
		Example: `  # one sentence, then the preset it describes
  guitar-modeler-mcp chat --say "a warm clean with a hall and a slapback for a ge200"

  # the console: a sentence per turn, examples first, then ` + "`write`" + `
  guitar-modeler-mcp chat --out ./out`,
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return runChat(cmd, flags, say) },
	}
	addConfigureFlags(cmd, &flags)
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
	answers, written, err := chat.RunConsole(conversation, cmd.InOrStdin(), out)
	if err != nil || !written {
		return err
	}
	return writeChatPreset(cmd, flags, answers)
}

// chatOnce is the version a pipe or a test uses: one sentence, then the preset.
func chatOnce(cmd *cobra.Command, flags configureFlags, conversation *chat.Conversation, out io.Writer, say string) error {
	turn := conversation.Say(say)
	if err := chat.WriteLines(out, turn.Lines()); err != nil {
		return err
	}
	if !turn.Ready {
		return errors.New(chat.QuestionText(turn.Open, turn.Options))
	}
	return writeChatPreset(cmd, flags, turn.Answers)
}

// writeChatPreset is the configurator's own path, fed from the conversation: the
// same recipe, the same draft, the same report - and, on the console's stream,
// where the files went and the chain they hold.
func writeChatPreset(cmd *cobra.Command, flags configureFlags, answers configure.Answers) error {
	result, err := configure.Draft(answers, flags.model, flags.name, sketch.Choices(flags.amp, flags.cab)...)
	if err != nil {
		return err
	}
	written, err := writeDraftReport(cmd, result, answers.Device, recipeApplyFlags{
		model: flags.model, outDir: flags.outDir, name: flags.name, irOnly: flags.irOnly,
	})
	if err != nil {
		return err
	}
	console := cmd.ErrOrStderr()
	return chainview.Report(console, written, result.Preset, chainview.Width(console))
}
