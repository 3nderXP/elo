package tui

import (
	"cmp"
	"errors"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/update"
)

// suggest detects a good answer for every question of the guide.
func (o operations) suggest(chosen settings.Preferences, minecraft, suggestedMinecraft string) *guideChoices {
	choices := &guideChoices{
		preferences: chosen,
		minecraft:   minecraft,
		directory:   newTextField(description{}, cmp.Or(minecraft, suggestedMinecraft)),

		otherTerminal: newTextField(description{}, ""),
	}
	program := o.core.Program
	if !program.IsInstalled {
		return choices
	}
	saved, err := program.Installation.Shortcut()
	if err != nil {
		return choices
	}
	choices.asksTerminal = true
	choices.terminals = program.Desktop.Terminals()
	isKnown := slices.ContainsFunc(choices.terminals, func(known update.Terminal) bool { return known.Command == saved.Terminal.Command })
	if saved.IsEnabled && !isKnown {
		choices.terminals = append([]update.Terminal{saved.Terminal}, choices.terminals...)
	}
	choices.terminal = suggestedTerminal(choices.terminals, saved)
	choices.savedTerminal = choices.terminal
	return choices
}

func (o operations) finishGuide(choices guideChoices) tea.Cmd {
	return func() tea.Msg {
		notice, err := o.applyDirectory(choices)
		if err != nil {
			return failed{problem: err}
		}
		if err := o.core.Links.SavePreferences(choices.preferences); err != nil {
			return failed{problem: err}
		}
		if choices.terminal == choices.savedTerminal {
			return finished{notice: notice}
		}
		chosen, exists := o.chosenTerminal(choices)
		if !exists {
			return failed{problem: update.TerminalNotFoundError{Command: choices.otherTerminal.value()}}
		}
		if err := o.core.Program.Installation.ChangeTerminal(o.core.Program.Desktop, chosen); err != nil {
			return failed{problem: err}
		}
		return finished{notice: notice}
	}
}

// chosenTerminal is empty for no shortcut.
func (o operations) chosenTerminal(choices guideChoices) (chosen update.Terminal, exists bool) {
	if choices.terminal < len(choices.terminals) {
		return choices.terminals[choices.terminal], true
	}
	if choices.isOtherTerminal() {
		return o.findTerminal(choices.otherTerminal.value())
	}
	return update.Terminal{}, true
}

func (o operations) findTerminal(typed string) (found update.Terminal, exists bool) {
	return o.core.Program.Desktop.FindTerminal(o.typedPath(typed))
}

func (o operations) applyDirectory(choices guideChoices) (notice string, err error) {
	saved, path := o.text.Guide.Saved, o.typedPath(choices.directory.value())
	if choices.onlyPreferences || path == choices.minecraft {
		return saved, nil
	}
	if choices.minecraft != "" {
		_, err := o.core.Links.ChangeMinecraft(path)
		return saved, err
	}
	path, err = settings.Initialize(o.core.Home, path)
	if _, done := errors.AsType[settings.AlreadyInitializedError](err); done {
		return explain.Error(err, o.text), nil
	}
	return o.text.Setup.Initialized(path), err
}
