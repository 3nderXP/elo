package cli

import "github.com/spf13/cobra"

const (
	versionTemplate = "Elo {{.Version}}\n"
	versionExamples = "  elo version\n  elo --version\n  elo -v"
)

func newVersionCommand(version, description string) *cobra.Command {
	return &cobra.Command{
		Use:     "version",
		Short:   description,
		Example: versionExamples,
		Args:    rejectArguments,
		Run: func(cmd *cobra.Command, _ []string) {
			cmd.Printf("Elo %s\n", version)
		},
	}
}
