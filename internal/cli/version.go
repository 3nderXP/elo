package cli

import "github.com/spf13/cobra"

const versionTemplate = "Elo {{.Version}}\n"

func newVersionCommand(version string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show the installed Elo version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			cmd.Printf("Elo %s\n", version)
		},
	}
}
