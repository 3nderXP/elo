package cli

import "github.com/spf13/cobra"

const (
	versionTemplate = "Elo {{.Version}}\n"
	versionExamples = "  elo version\n  elo --version\n  elo -v"
)

func (a App) newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "version",
		Short:   a.Messages.Commands.Version.Summary,
		Long:    a.Messages.Commands.Version.Details,
		Example: versionExamples,
		Args:    rejectArguments,
		Run: func(cmd *cobra.Command, _ []string) {
			cmd.Printf("Elo %s\n", a.Version)
		},
	}
}
