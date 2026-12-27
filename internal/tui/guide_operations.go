package tui

import (
	"errors"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/update"
)

// guideChoices start with the suggestions, and nothing is saved before the last step.
type guideChoices struct {
	preferences settings.Preferences
	// onlyPreferences is for who already used Elo without an interface like this one.
	onlyPreferences bool
	// isNew is true before the first setup.
	isNew bool

	// asksTerminal is false where Elo has no shortcut to change.
	asksTerminal  bool
	terminal      finding[update.Terminal]
	savedTerminal int

	launcher      finding[launcher.Launcher]
	savedLauncher string

	folder finding[launcher.Folder]
	// followed is the launcher that the suggestion of the folder is for.
	followed launcher.Launcher
	// minecraft is the folder in use. It is empty while there is none.
	minecraft string
}

// suggest detects a good answer for every question of the guide.
func (o operations) suggest(chosen settings.Preferences, minecraft string) *guideChoices {
	choices := &guideChoices{
		preferences:   chosen,
		isNew:         !settings.IsInitialized(o.core.Home),
		terminal:      newFinding[update.Terminal](nil),
		launcher:      newFinding(o.core.Launchers.Installed()),
		savedLauncher: o.core.Launchers.Chosen(),
		folder:        newFinding(o.core.Launchers.Folders()),
		minecraft:     minecraft,
	}
	choices.suggestLauncher()
	choices.followed = o.launcherOf(choices)
	choices.suggestFolder(choices.followed)
	o.suggestTerminal(choices)
	return choices
}

// suggestLauncher leaves the choice for later when it would be only a guess.
func (c *guideChoices) suggestLauncher() {
	saved := slices.IndexFunc(c.launcher.found, func(found launcher.Launcher) bool { return found.Path == c.savedLauncher })
	switch {
	case saved >= 0:
		c.launcher.chosen = saved
	case c.savedLauncher != "":
		c.launcher.other.fill(c.savedLauncher)
		c.launcher.chooseOther()
	case len(c.launcher.found) != 1:
		c.launcher.chooseNone()
	}
}

// follow only suggests a folder again for another launcher, to keep what the user chose.
func (c *guideChoices) follow(chosen launcher.Launcher) {
	if chosen == c.followed {
		return
	}
	c.followed = chosen
	c.suggestFolder(chosen)
}

// suggestFolder keeps the one in use, unless the launcher cannot start the game from there.
func (c *guideChoices) suggestFolder(chosen launcher.Launcher) {
	c.folder.found = launcher.FoldersFor(chosen, c.folder.found)
	keeps := c.minecraft != "" && chosen.StartsFrom(c.minecraft)
	inUse := slices.IndexFunc(c.folder.found, func(folder launcher.Folder) bool { return folder.Path == c.minecraft })
	suitable := slices.IndexFunc(c.folder.found, func(folder launcher.Folder) bool { return chosen.StartsFrom(folder.Path) })
	switch {
	case suitable >= 0 && !keeps:
		c.folder.chosen = suitable
	case inUse >= 0:
		c.folder.chosen = inUse
	case c.minecraft != "":
		c.folder.other.fill(c.minecraft)
		c.folder.chooseOther()
	default:
		c.folder.chooseNone()
	}
}

func (o operations) suggestTerminal(choices *guideChoices) {
	program := o.core.Program
	if !program.IsInstalled {
		return
	}
	known, err := program.Installation.Choices(program.Desktop)
	if err != nil {
		return
	}
	choices.asksTerminal = true
	choices.terminal.found, choices.terminal.chosen = known.Terminals, known.Current
	if _, hasShortcut := known.InUse(); !hasShortcut {
		choices.terminal.chooseNone()
	}
	choices.savedTerminal = choices.terminal.chosen
}

// launcherOf is empty while the user did not choose one that exists.
func (o operations) launcherOf(choices *guideChoices) launcher.Launcher {
	if known, exists := choices.launcher.known(); exists {
		return known
	}
	if !choices.launcher.isOther() {
		return launcher.Launcher{}
	}
	typed, _ := o.findLauncher(choices.launcher.other.value())
	return typed
}

func (o operations) findLauncher(typed string) (launcher.Launcher, error) {
	return o.core.Launchers.Find(o.typedPath(typed))
}

// folderOf is empty for who does not have Minecraft yet.
func (o operations) folderOf(choices *guideChoices) string {
	if known, exists := choices.folder.known(); exists {
		return known.Path
	}
	if !choices.folder.isOther() {
		return ""
	}
	return o.typedPath(choices.folder.other.value())
}

func (o operations) finishGuide(choices guideChoices) tea.Cmd {
	return func() tea.Msg {
		notice, err := o.applyFolder(&choices)
		if err != nil {
			return failed{problem: err}
		}
		if err := o.core.Links.SavePreferences(choices.preferences); err != nil {
			return failed{problem: err}
		}
		if choices.onlyPreferences {
			return finished{notice: notice}
		}
		chosen, terminalProblem := o.applyTerminal(choices)
		if err := errors.Join(o.applyLauncher(&choices), terminalProblem); err != nil {
			return failed{problem: err}
		}
		if chosen.IsGuess {
			return o.tryTerminal(chosen)()
		}
		return finished{notice: notice}
	}
}

func (o operations) applyLauncher(choices *guideChoices) error {
	path := o.launcherOf(choices).Path
	if path == "" || path == choices.savedLauncher {
		return nil
	}
	_, err := o.core.Launchers.Choose(path)
	return err
}

// applyTerminal saves even one that needs a test, because the user may leave without it.
func (o operations) applyTerminal(choices guideChoices) (chosen update.Terminal, err error) {
	if choices.terminal.chosen == choices.savedTerminal {
		return update.Terminal{}, nil
	}
	chosen, exists := o.chosenTerminal(choices.terminal)
	if !exists {
		return update.Terminal{}, update.TerminalNotFoundError{Command: choices.terminal.other.value()}
	}
	return chosen, o.core.Program.Installation.ChangeTerminal(o.core.Program.Desktop, chosen)
}

// chosenTerminal is empty for no shortcut.
func (o operations) chosenTerminal(terminals finding[update.Terminal]) (chosen update.Terminal, exists bool) {
	if known, exists := terminals.known(); exists {
		return known, true
	}
	if terminals.isOther() {
		return o.findTerminal(terminals.other.value())
	}
	return update.Terminal{}, true
}

// canHideTitleBar is false without a shortcut, and while the typed terminal does not exist.
func (o operations) canHideTitleBar(terminals finding[update.Terminal]) bool {
	chosen, exists := o.chosenTerminal(terminals)
	return exists && o.core.Program.Desktop.CanHideTitleBar(chosen)
}

func (o operations) applyFolder(choices *guideChoices) (notice string, err error) {
	saved, path := o.text.Guide.Saved, o.folderOf(choices)
	if choices.onlyPreferences || !choices.isNew && path == choices.minecraft {
		return saved, nil
	}
	if !choices.isNew {
		_, err := o.core.Links.ChangeMinecraft(path)
		return saved, err
	}
	notice, err = o.initialize(path)
	if _, done := errors.AsType[settings.AlreadyInitializedError](err); done {
		return explain.Error(err, o.text), nil
	}
	return notice, err
}

func (o operations) initialize(path string) (notice string, err error) {
	if path == "" {
		return o.text.Setup.WithoutMinecraft, settings.InitializeWithoutMinecraft(o.core.Home)
	}
	used, err := settings.Initialize(o.core.Home, path)
	return o.text.Setup.Initialized(used), err
}
