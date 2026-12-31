package cli

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"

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

const sign = `
  █▀▀ █   █▀█
  █▀▀ █   █ █
  ▀▀▀ ▀▀▀ ▀▀▀
`

func (o Output) drawSign() {
	for line := range strings.SplitSeq(sign, "\n") {
		fmt.Fprintln(o, o.paint(line, good))
	}
}

// drawHelp gives the same help as usual, with titles and colors in a terminal.
func (a App) drawHelp(usual func(*cobra.Command, []string)) func(*cobra.Command, []string) {
	return func(command *cobra.Command, args []string) {
		output := a.Console.Stdout
		if !output.IsTerminal {
			usual(command, args)
			return
		}
		var text bytes.Buffer
		command.SetOut(&text)
		usual(command, args)
		command.SetOut(output)
		if !command.HasParent() {
			output.drawSign()
		}
		for line := range strings.SplitSeq(strings.TrimRight(text.String(), "\n"), "\n") {
			fmt.Fprintln(output, output.helpLine(line, a.Messages.Help))
		}
	}
}

var (
	helpOfCommand = regexp.MustCompile(`^  ([a-z][\w-]*)(\s{2,}\S.*)$`)
	helpOfFlag    = regexp.MustCompile(`^(\s+)((?:-\w, )?--[\w-]+)( \S+)?(\s{2,}\S.*)$`)
	exampleOfUse  = regexp.MustCompile(`^  elo\b`)
)

func (o Output) helpLine(line string, titles i18n.HelpMessages) string {
	known := []string{titles.Usage, titles.Commands, titles.Examples, titles.Flags, titles.GlobalFlags, titles.MoreAbout}
	if slices.Contains(known, line) {
		return o.title(strings.TrimSuffix(line, ":"))
	}
	if exampleOfUse.MatchString(line) {
		return o.paint(line, naming)
	}
	if parts := helpOfCommand.FindStringSubmatch(line); parts != nil {
		return "  " + o.paint(parts[1], good) + parts[2]
	}
	if parts := helpOfFlag.FindStringSubmatch(line); parts != nil {
		return parts[1] + o.paint(parts[2], good) + o.paint(parts[3], faint) + parts[4]
	}
	return line
}
