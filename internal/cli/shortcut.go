package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/update"
)

const (
	shortcutExamples = `  elo shortcut
  elo shortcut set kitty
  elo shortcut test`

	setTerminalExamples = `  elo shortcut set kitty
  elo shortcut set /opt/kitty/bin/kitty
  elo shortcut set "myterm --run {cmd}"`
)

func (a App) newShortcutCommand() *cobra.Command {
	text := a.Messages.Commands
	command := &cobra.Command{
		Use:     "shortcut",
		Short:   text.Shortcut.Summary,
		Long:    text.Shortcut.Details,
		Example: shortcutExamples,
		Args:    rejectUnknownCommand,
		RunE:    func(*cobra.Command, []string) error { return a.showShortcut() },
	}
	command.AddCommand(
		&cobra.Command{
			Use:   "list",
			Short: text.ListTerminals.Summary,
			Long:  text.ListTerminals.Details,
			Args:  rejectArguments,
			RunE:  func(*cobra.Command, []string) error { return a.listTerminals() },
		},
		&cobra.Command{
			Use:     "set <terminal>",
			Short:   text.SetTerminal.Summary,
			Long:    text.SetTerminal.Details,
			Example: setTerminalExamples,
			Args:    requireAll("<terminal>"),
			RunE:    func(command *cobra.Command, args []string) error { return a.setTerminal(command.Context(), args[0]) },
		},
		&cobra.Command{
			Use:   "test",
			Short: text.TestTerminal.Summary,
			Long:  text.TestTerminal.Details,
			Args:  rejectArguments,
			RunE:  func(command *cobra.Command, _ []string) error { return a.testTerminal(command.Context()) },
		},
		&cobra.Command{
			Use:   "remove",
			Short: text.RemoveShortcut.Summary,
			Long:  text.RemoveShortcut.Details,
			Args:  rejectArguments,
			RunE:  func(*cobra.Command, []string) error { return a.removeShortcut() },
		},
	)
	return command
}

func (a App) showShortcut() error {
	installed, err := a.Program.installation()
	if err != nil {
		return err
	}
	choices, err := installed.Choices(a.Program.Desktop)
	if err != nil {
		return err
	}
	text := a.Messages.Shortcut
	terminal, exists := choices.InUse()
	if !exists {
		a.inform(text.None)
		return nil
	}
	if !a.Program.Desktop.Has(terminal) {
		a.warn(text.Lost(terminal.Name()) + " " + text.HowToChoose)
		return nil
	}
	a.reportTerminal(terminal)
	return nil
}

func (a App) reportTerminal(terminal update.Terminal) {
	text := a.Messages.Shortcut
	if terminal.Mode == update.ByHand {
		a.inform(text.OpensOnly(terminal.Name()))
		return
	}
	a.inform(text.Opens(terminal.Name()))
}

func (a App) listTerminals() error {
	installed, err := a.Program.installation()
	if err != nil {
		return err
	}
	choices, err := installed.Choices(a.Program.Desktop)
	if err != nil {
		return err
	}
	if len(choices.Terminals) == 0 {
		a.inform(a.Messages.Shortcut.NoneFound)
		return nil
	}
	for position, terminal := range choices.Terminals {
		mark := " "
		if position == choices.Current {
			mark = "*"
		}
		fmt.Fprintln(a.Console.Stdout, strings.TrimRight(fmt.Sprintf("%s %-22s %s %s", mark, terminal.Name(), terminal.Command, terminal.Arguments), " "))
	}
	return nil
}

// setTerminal only tests a terminal that it does not know, and only where somebody can see
// the window.
func (a App) setTerminal(ctx context.Context, command string) error {
	installed, err := a.Program.installation()
	if err != nil {
		return err
	}
	chosen, exists := a.Program.Desktop.FindTerminal(command)
	if !exists {
		return update.TerminalNotFoundError{Command: command}
	}
	if chosen.IsGuess && a.Console.Input.IsTerminal() {
		return a.tryTerminal(ctx, installed, chosen)
	}
	if err := installed.ChangeTerminal(a.Program.Desktop, chosen); err != nil {
		return err
	}
	a.reportTerminal(chosen)
	if chosen.IsGuess {
		a.warn(a.Messages.Shortcut.Unproven + " " + a.Messages.Shortcut.HowToTest)
	}
	return nil
}

func (a App) testTerminal(ctx context.Context) error {
	installed, err := a.Program.installation()
	if err != nil {
		return err
	}
	choices, err := installed.Choices(a.Program.Desktop)
	if err != nil {
		return err
	}
	terminal, exists := choices.InUse()
	if !exists {
		return noShortcutError{}
	}
	if !a.Program.Desktop.Has(terminal) {
		return update.TerminalNotFoundError{Command: terminal.Command}
	}
	if !a.Console.Input.IsTerminal() {
		return confirmationTerminalError{}
	}
	return a.tryTerminal(ctx, installed, terminal)
}

// tryTerminal saves the way that worked. When none did, the shortcut opens only the terminal.
func (a App) tryTerminal(ctx context.Context, installed update.Installation, terminal update.Terminal) error {
	ctx, stop := stopWhenAsked(ctx)
	defer stop()
	text := a.Messages.Shortcut
	terminal.HidesTitleBar = a.hidesTitleBar()
	trial, err := installed.NewTrial(a.Program.Desktop, terminal, text.InTheWindow)
	if err != nil {
		return err
	}
	defer trial.End()
	a.inform(text.TestingIn(terminal.Name()))
	way, isFound, err := a.firstAccepted(ctx, trial)
	if err != nil {
		return err
	}
	if !isFound {
		way = terminal.In(update.ByHand)
	}
	if err := installed.ChangeTerminal(a.Program.Desktop, way); err != nil {
		return err
	}
	if !isFound {
		a.warn(text.ByHand(terminal.Name()))
		return nil
	}
	a.reportTerminal(way)
	return nil
}

func (a App) firstAccepted(ctx context.Context, trial *update.Trial) (way update.Terminal, isFound bool, err error) {
	for {
		way, isFound, err := trial.Next(ctx)
		if err != nil || !isFound {
			return update.Terminal{}, false, err
		}
		var isAccepted bool
		err = unlessStopped(ctx, func() (err error) {
			isAccepted, err = a.Console.ask(a.trialQuestion(way), a.Messages.Confirmation)
			return err
		})
		if err != nil || isAccepted {
			return way, isAccepted, err
		}
	}
}

func (a App) trialQuestion(way update.Terminal) string {
	if way.OpensOnlyElo() {
		return a.Messages.Shortcut.QuestionOfElo(way.Name())
	}
	return a.Messages.Shortcut.Question(way.Name())
}

func (a App) removeShortcut() error {
	installed, err := a.Program.installation()
	if err != nil {
		return err
	}
	if err := installed.ChangeTerminal(a.Program.Desktop, update.Terminal{}); err != nil {
		return err
	}
	a.inform(a.Messages.Shortcut.Removed)
	return nil
}
