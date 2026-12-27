package tui

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/tui/widget"
	"github.com/3nderXP/elo/internal/update"
)

// terminalLost means that the shortcut had to open another terminal, or opens nothing.
type terminalLost struct{ terminal update.Terminal }

// shortcutInUse is what the settings say about the shortcut.
type shortcutInUse struct {
	// terminal is empty without a shortcut.
	terminal string
	// keepsTitleBar is true for a terminal that cannot hide it.
	keepsTitleBar bool
}

func (o operations) lookForTerminal() tea.Msg {
	if !o.core.Program.IsInstalled {
		return nil
	}
	lost, isLost := o.core.Program.Installation.LostTerminal(o.core.Program.Desktop)
	if !isLost {
		return nil
	}
	return terminalLost{terminal: lost}
}

func (o operations) changeShortcut() tea.Msg {
	choices, err := o.core.Program.Installation.Choices(o.core.Program.Desktop)
	if err != nil {
		return failed{problem: err}
	}
	return offered{window: o.newTerminalPicker(choices)}
}

func (o operations) newTerminalPicker(choices update.Choices) *picker {
	text, terminals := o.text.Shortcut, choices.Terminals
	current, hasShortcut := choices.InUse()
	options := append(terminalItems(terminals), widget.Item{Title: text.Another}, widget.Item{Title: o.text.Program.WithoutShortcut})
	canTest := hasShortcut && o.core.Program.Desktop.Has(current)
	if canTest {
		options = append(options, widget.Item{Title: text.Test})
	}
	start := choices.Current
	if !hasShortcut {
		start = len(terminals) + 1
	}
	created := newDetailedPicker(text.Title, options, start, func(position int) response {
		switch position {
		case len(terminals):
			return response{overlay: newTerminalForm(o.text, o)}
		case len(terminals) + 1:
			return response{operation: o.useTerminal(update.Terminal{})}
		case len(terminals) + 2:
			return response{operation: o.tryTerminal(current)}
		}
		return response{operation: o.useTerminal(terminals[position])}
	})
	created.introduction = o.describeShortcut(current, hasShortcut, canTest)
	return created
}

func (o operations) shortcutInUse() shortcutInUse {
	program := o.core.Program
	if !program.IsInstalled {
		return shortcutInUse{}
	}
	shortcut, err := program.Installation.Shortcut()
	if err != nil || !shortcut.IsEnabled {
		return shortcutInUse{}
	}
	inUse := shortcutInUse{terminal: shortcut.Terminal.Name(), keepsTitleBar: !program.Desktop.CanHideTitleBar(shortcut.Terminal)}
	// Older versions saved some terminals without their names.
	if found, exists := program.Desktop.FindTerminal(shortcut.Terminal.Command); exists {
		inUse.terminal = found.Name()
	}
	return inUse
}

// offerToOpenAgain is for a choice about the title bar, which an open window cannot follow. It
// asks nothing where the choice changes nothing.
func (o operations) offerToOpenAgain(save tea.Cmd, chosen settings.Preferences) tea.Cmd {
	return func() tea.Msg {
		if problem := save(); problem != nil {
			return problem
		}
		program, text := o.core.Program, o.text.Settings
		if !program.IsInstalled {
			return nil
		}
		shortcut, err := program.Installation.Shortcut()
		if err != nil || !shortcut.IsEnabled || !program.Desktop.CanHideTitleBar(shortcut.Terminal) {
			return nil
		}
		return asked{
			title: text.TitleBar, question: text.OpenAgainQuestion, accept: text.OpenAgain, decline: text.Later,
			apply: func() tea.Msg {
				if err := program.Installation.OpenAgain(program.Desktop, !chosen.TitleBar); err != nil {
					return failed{problem: err}
				}
				return openedAgain{}
			},
		}
	}
}

// terminalItems shows where each one is, because two may have the same name.
func terminalItems(terminals []update.Terminal) []widget.Item {
	items := make([]widget.Item, len(terminals))
	for i, terminal := range terminals {
		items[i] = widget.Item{Title: terminal.Name(), Detail: shortPath(terminal.Command)}
	}
	return items
}

func (o operations) describeShortcut(current update.Terminal, exists, isInstalled bool) string {
	text := o.text.Shortcut
	switch {
	case !exists:
		return text.None
	case !isInstalled:
		return text.Lost(current.Name())
	}
	return o.describeTerminal(current)
}

func (o operations) describeTerminal(terminal update.Terminal) string {
	if terminal.Mode == update.ByHand {
		return o.text.Shortcut.OpensOnly(terminal.Name())
	}
	return o.text.Shortcut.Opens(terminal.Name())
}

func (o operations) findTerminal(typed string) (found update.Terminal, exists bool) {
	if !strings.Contains(typed, update.ProgramMark) {
		typed = o.typedPath(typed)
	}
	return o.core.Program.Desktop.FindTerminal(typed)
}

func (o operations) useOtherTerminal(typed string) tea.Cmd {
	return func() tea.Msg {
		found, exists := o.findTerminal(typed)
		if !exists {
			return failed{problem: update.TerminalNotFoundError{Command: strings.TrimSpace(typed)}}
		}
		return o.useTerminal(found)()
	}
}

// useTerminal only tests one that it does not know. Without a command there is no shortcut.
func (o operations) useTerminal(chosen update.Terminal) tea.Cmd {
	if chosen.IsGuess {
		return o.tryTerminal(chosen)
	}
	notice := o.text.Shortcut.Removed
	if chosen.Command != "" {
		notice = o.describeTerminal(chosen)
	}
	return attempt(func() error {
		return o.core.Program.Installation.ChangeTerminal(o.core.Program.Desktop, chosen)
	}, notice)
}

// tryTerminal opens test windows until the user saw one that works.
func (o operations) tryTerminal(terminal update.Terminal) tea.Cmd {
	return func() tea.Msg {
		terminal.HidesTitleBar = !settings.PreferencesIn(o.core.Home).TitleBar
		trial, err := o.core.Program.Installation.NewTrial(o.core.Program.Desktop, terminal, o.text.Shortcut.InTheWindow)
		if err != nil {
			return failed{problem: err}
		}
		o.work.discard = func() { _ = trial.End() }
		return o.goOnTrying(trial, terminal)()
	}
}

func (o operations) goOnTrying(trial *update.Trial, terminal update.Terminal) tea.Cmd {
	return o.work.watchAs(o.text.Shortcut.Testing, func(ctx context.Context, report func(addon.Progress)) tea.Msg {
		trial.Report = func(tried, total int) {
			report(addon.Progress{Name: terminal.Name(), Done: tried, Total: total})
		}
		way, isFound, err := trial.Next(ctx)
		if err != nil {
			_ = trial.End()
			return failed{problem: err}
		}
		if !isFound {
			return o.openByHand(trial, terminal)
		}
		return o.askWhetherItWorked(trial, terminal, way)
	})
}

func (o operations) askWhetherItWorked(trial *update.Trial, terminal, way update.Terminal) tea.Msg {
	text := o.text.Shortcut
	question := text.Question(way.Name())
	if way.OpensOnlyElo() {
		question = text.QuestionOfElo(way.Name())
	}
	return asked{
		title:    text.Testing,
		question: question,
		accept:   text.Works,
		apply:    func() tea.Msg { return o.useProvenTerminal(trial, way) },
		another:  alternative{label: text.TryAnother, ask: o.goOnTrying(trial, terminal)},
		dismiss:  func() tea.Msg { _ = trial.End(); return nil },
	}
}

func (o operations) useProvenTerminal(trial *update.Trial, way update.Terminal) tea.Msg {
	way.IsGuess = false
	return o.saveTried(trial, way, finished{notice: o.describeTerminal(way)})
}

// openByHand is what is left when no way of opening Elo worked.
func (o operations) openByHand(trial *update.Trial, terminal update.Terminal) tea.Msg {
	return o.saveTried(trial, terminal.In(update.ByHand), told{
		heading: o.text.Shortcut.Title, advice: o.text.Shortcut.ByHand(terminal.Name()),
	})
}

func (o operations) saveTried(trial *update.Trial, chosen update.Terminal, answer tea.Msg) tea.Msg {
	_ = trial.End()
	if err := o.core.Program.Installation.ChangeTerminal(o.core.Program.Desktop, chosen); err != nil {
		return failed{problem: err}
	}
	return answer
}
