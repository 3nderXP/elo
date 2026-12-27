package cli

import (
	"path/filepath"
	"slices"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/update"
)

// Program is what the commands about Elo itself need from the system.
type Program struct {
	Executable func() (string, error)
	Icon       []byte
	// System is the name of the published archives for this computer.
	System     string
	CanInstall bool
	SearchPath string
	Releases   update.Releases
	Runner     update.Runner
	Desktop    update.Desktop
	// Leave starts a program that goes on alone, after this one ends.
	Leave func(program string, arguments ...string) error
	// OpenIn puts a terminal running a program in the place of this process.
	OpenIn func(terminal update.Terminal, program string) error
}

func (p Program) installation() (update.Installation, error) {
	executable, err := p.Executable()
	if err != nil {
		return update.Installation{}, err
	}
	return update.Locate(executable)
}

func (p Program) updater() (update.Updater, error) {
	installed, err := p.installation()
	if err != nil {
		return update.Updater{}, err
	}
	return update.Updater{Installation: installed, Releases: p.Releases, Runner: p.Runner, System: p.System}, nil
}

func (p Program) isInSearchPath(folder string) bool {
	return slices.ContainsFunc(filepath.SplitList(p.SearchPath), func(entry string) bool {
		return filepath.Clean(entry) == filepath.Clean(folder)
	})
}

// newLaunchCommand is what the shortcut runs.
func (a App) newLaunchCommand() *cobra.Command {
	return &cobra.Command{
		Use:    "launch",
		Short:  a.Messages.Commands.Launch.Summary,
		Long:   a.Messages.Commands.Launch.Details,
		Hidden: true,
		Args:   rejectArguments,
		RunE:   func(*cobra.Command, []string) error { return a.launch() },
	}
}

func (a App) hidesTitleBar() bool { return !settings.PreferencesIn(a.Home).TitleBar }

func (a App) launch() error {
	installed, err := a.Program.installation()
	if err != nil {
		return err
	}
	terminal, err := installed.TerminalToOpen(a.Program.Desktop)
	if err != nil {
		return err
	}
	terminal.HidesTitleBar = a.hidesTitleBar()
	return a.Program.OpenIn(terminal, installed.Program())
}
