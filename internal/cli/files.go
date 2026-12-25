package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
)

const (
	fileRow = "%-32s %s\n"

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
	fmt.Fprintf(a.Console.Stdout, fileRow, text.FileColumn, text.OwnerColumn)
	for _, listed := range files {
		fmt.Fprintf(a.Console.Stdout, fileRow, listed.Path, explain.Ownership(listed.Ownership, text))
	}
	return nil
}

func (a App) chooseOwnership(path string, chosen instance.Ownership) error {
	if err := a.links().ChooseOwnership(path, chosen == instance.Own); err != nil {
		return err
	}
	text := a.Messages.Files
	a.inform(text.Chosen(path, explain.Ownership(chosen, text)))
	return nil
}
