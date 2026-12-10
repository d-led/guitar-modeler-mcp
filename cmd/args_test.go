package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestACommandThatTakesNoArgumentRefusesOne: a word typed after a command that
// takes none used to be ignored in silence, so the answer a person read was to a
// question they had not asked.
func TestACommandThatTakesNoArgumentRefusesOne(t *testing.T) {
	for _, cmd := range runnableCommands(Root()) {
		if len(strings.Fields(cmd.Use)) > 1 {
			continue // the use line names the argument
		}
		if cmd.Args == nil {
			t.Errorf("%s: takes no argument but accepts one in silence", cmd.CommandPath())
			continue
		}
		err := cmd.Args(cmd, []string{"stray"})
		if err == nil {
			t.Errorf("%s: accepted an argument it does not take", cmd.CommandPath())
			continue
		}
		if strings.Contains(err.Error(), "unknown command") {
			t.Errorf("%s: the refusal calls the argument an unknown command, which sends a reader looking for one",
				cmd.CommandPath())
		}
	}
}

// runnableCommands is every command that does work, parents excluded.
func runnableCommands(c *cobra.Command) []*cobra.Command {
	var out []*cobra.Command
	for _, child := range c.Commands() {
		if child.RunE != nil || child.Run != nil {
			out = append(out, child)
		}
		out = append(out, runnableCommands(child)...)
	}
	return out
}
