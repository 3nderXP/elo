package cli

import (
	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
)

const (
	separateExamples = "  elo files separate xaero"
	shareExamples    = "  elo files share options.txt"
)

func (a App) newFilesCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "files",
		Short: a.Messages.Commands.Files.Summary,
		Long:  a.Messages.Commands.Files.Details,
		Args:  rejectUnknownCommand,
		RunE: func(*cobra.Command, []string) error {
			return a.listFiles()
		},
	}
	command.AddCommand(
		&cobra.Command{
			Use:     "separate <file>",
			Short:   a.Messages.Commands.SeparateFile.Summary,
			Long:    a.Messages.Commands.SeparateFile.Details,
			Example: separateExamples,
			Args:    requireAll("<file>"),
			RunE:    func(_ *cobra.Command, args []string) error { return a.chooseOwnership(args[0], instance.Own) },
		},
		&cobra.Command{
			Use:     "share <file>",
			Short:   a.Messages.Commands.ShareFile.Summary,
			Long:    a.Messages.Commands.ShareFile.Details,
			Example: shareExamples,
			Args:    requireAll("<file>"),
			RunE:    func(_ *cobra.Command, args []string) error { return a.chooseOwnership(args[0], instance.Common) },
		},
	)
	return command
}

func (a App) listFiles() error {
	files, err := a.links().ExtraFiles()
	if err != nil {
		return err
	}
	text := a.Messages.Files
	if len(files) == 0 {
		a.inform(text.None)
		return nil
	}
	shown := table{columns: []column{{text.FileColumn, 32}, {text.OwnerColumn, 0}}, keepsLonger: true}
	for _, listed := range files {
		shown.add(plain(string(listed.Path)), tag(explain.Ownership(listed.Ownership, text), toneOfOwnership(listed.Ownership)))
	}
	a.Console.Stdout.show(shown)
	return nil
}

func (a App) chooseOwnership(path string, chosen instance.Ownership) error {
	if err := a.links().ChooseOwnership(path, chosen == instance.Own); err != nil {
		return err
	}
	text := a.Messages.Files
	a.succeed(text.Chosen(path, explain.Ownership(chosen, text)))
	return nil
}
