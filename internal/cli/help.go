package cli

import (
	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/i18n"
)

func (a App) newHelpCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "help [command] [subcommand]",
		Short: a.Messages.Commands.Help.Summary,
		Long:  a.Messages.Commands.Help.Details,
		RunE: func(cmd *cobra.Command, path []string) error {
			target, unmatched, err := cmd.Root().Find(path)
			if err != nil {
				return err
			}
			if len(unmatched) > 0 {
				return unknownCommandError{parent: target.CommandPath(), name: unmatched[0]}
			}
			return target.Help()
		},
	}
}

// Cobra's own template has its titles fixed in English.
func usageTemplate(messages i18n.HelpMessages) string {
	return messages.Usage + `{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if .HasExample}}

` + messages.Examples + `
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}

` + messages.Commands + `{{range .Commands}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

` + messages.Flags + `
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

` + messages.GlobalFlags + `
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableSubCommands}}

` + messages.MoreAbout + `
  {{.CommandPath}} [command] --help{{end}}
`
}
