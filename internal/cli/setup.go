package cli

import (
	"cmp"
	"errors"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/update"
)

// newSetupCommand is what the installers and the updater run in a new version, so its flags
// cannot change.
func (a App) newSetupCommand() *cobra.Command {
	var request update.Request
	command := &cobra.Command{
		Use:    "setup",
		Short:  a.Messages.Commands.Setup.Summary,
		Long:   a.Messages.Commands.Setup.Details,
		Hidden: true,
		Args:   rejectArguments,
		RunE:   func(*cobra.Command, []string) error { return a.setUp(request) },
	}
	flags, text := command.Flags(), a.Messages.Flags
	flags.StringVar(&request.Root, "install-dir", "", text.InstallFolder)
	flags.StringVar(&request.CommandFolder, "bin-dir", "", text.CommandFolder)
	flags.StringVar(&request.Repository, "repo", update.DefaultRepository, text.Repository)
	flags.StringVar(&request.Version, "ref", a.Version, text.InstalledVersion)
	flags.StringVar(&request.Terminal, "terminal", "", text.Terminal)
	flags.BoolVar(&request.AsksAgain, "configure-shortcut", false, text.ConfigureShortcut)
	flags.BoolVar(&request.WithoutShortcut, "no-shortcut", false, text.NoShortcut)
	return command
}

func (a App) setUp(request update.Request) error {
	request.Root = cmp.Or(request.Root, a.Program.Folder)
	if request.Root == "" {
		return missingFlagError{flag: "--install-dir"}
	}
	if request.CommandFolder == "" && a.Program.Folder == "" {
		return missingFlagError{flag: "--bin-dir"}
	}
	executable, err := a.Program.Executable()
	if err != nil {
		return err
	}
	installer := update.Installer{Program: executable, Icon: a.Program.Icon, Desktop: a.Program.Desktop, Now: a.Now}
	setup, err := installer.Plan(request)
	if err != nil {
		return err
	}
	if setup.NeedsTerminal {
		if err := a.chooseTerminal(&setup, request.AsksAgain); err != nil {
			return err
		}
	}
	installed, err := setup.Apply()
	if err != nil {
		return err
	}
	a.reportSetup(request.Version, installed)
	return nil
}

func (a App) reportSetup(version string, installed update.Installed) {
	text := a.Messages.Program
	a.succeed(text.Installed(version, installed.Command))
	if installed.ShortcutProblem != nil {
		a.warn(text.ShortcutFailed(describe(installed.ShortcutProblem, a.Messages)))
	}
	if installed.ShortcutProblem == nil && installed.Shortcut.IsEnabled {
		a.succeed(text.ShortcutCreated(installed.Shortcut.Path))
	}
	if installed.Shortcut.Terminal.IsGuess {
		a.warn(a.Messages.Shortcut.Unproven + " " + a.Messages.Shortcut.HowToTest)
	}
	folder := filepath.Dir(installed.Command)
	if a.Program.isInSearchPath(folder) {
		return
	}
	if installed.IsCommandFound {
		a.inform(text.NewTerminalNeeded)
		return
	}
	a.warn(text.NotInSearchPath(folder))
}

// chooseTerminal takes the best guess, which the guide of the first start lets the user
// change, unless the user came here to choose.
func (a App) chooseTerminal(setup *update.Setup, asks bool) error {
	terminals := setup.Terminals
	if !asks || !a.Console.Input.IsTerminal() {
		if len(terminals) == 0 {
			return setup.UseTerminal(update.Terminal{})
		}
		return setup.UseTerminal(terminals[0])
	}
	text := a.Messages.Program
	options := make([]string, 0, len(terminals)+2)
	for _, terminal := range terminals {
		options = append(options, terminal.Label)
	}
	chosen, err := a.Console.choose(text.ChooseTerminal, append(options, text.OtherTerminal, text.WithoutShortcut), text.ChoiceHint)
	if err != nil {
		return err
	}
	switch chosen {
	case len(terminals):
		return a.useOtherTerminal(setup)
	case len(terminals) + 1:
		return setup.UseTerminal(update.Terminal{})
	}
	return setup.UseTerminal(terminals[chosen])
}

// useOtherTerminal asks again after a mistake, and gives up without an answer.
func (a App) useOtherTerminal(setup *update.Setup) error {
	for {
		command, err := a.Console.prompt(a.Messages.Program.TerminalCommand)
		if err != nil {
			return err
		}
		err = setup.UseCommand(command)
		if _, isMissing := errors.AsType[update.TerminalNotFoundError](err); !isMissing || command == "" {
			return err
		}
		a.warn(a.Messages.Guide.TerminalMissing(command))
	}
}
