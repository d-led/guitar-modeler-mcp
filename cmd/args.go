package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// noArgs refuses a word typed after a command that takes its input from flags.
// It says so instead of cobra's default, which calls the word an unknown command
// and sends a reader looking for a command they never typed.
func noArgs(c *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	return fmt.Errorf("%s takes no argument: %q is not a command, and %s's input is its flags (see %s --help)",
		c.CommandPath(), args[0], c.Name(), c.CommandPath())
}
