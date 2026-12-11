package cmd

import "github.com/spf13/cobra"

func newTranslateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "translate",
		Short: "Translate real-world hardware into device models",
	}
	cmd.AddCommand(
		translateSub("amp <query>", "Translate an amplifier description",
			func(a *app, query string) any { return a.cat.TranslateAmp(query) }),
		translateSub("cab <query>", "Translate a cabinet description",
			func(a *app, query string) any { return a.cat.TranslateCab(query) }),
		translateSub("mic <query>", "Translate a microphone description",
			func(a *app, query string) any { return a.cat.TranslateMic(query) }),
	)
	return cmd
}

// translateSub builds one translate subcommand: look the description up in the
// catalog and print what it maps to.
func translateSub(use, short string, lookup func(a *app, query string) any) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := newApp(cmd.OutOrStdout())
			if err != nil {
				return err
			}
			return a.printJSON(lookup(a, queryWords(args)))
		},
	}
}
