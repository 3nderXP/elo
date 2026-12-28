package tui

import (
	"context"
	"errors"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/loader"
	"github.com/3nderXP/elo/internal/tui/widget"
)

// play activates an instance and opens the launcher, which starts the game when it can.
func (o operations) play(name instance.Name) tea.Cmd {
	return func() tea.Msg {
		playIn := func(chosen launcher.Launcher) tea.Msg { return o.playIn(chosen, name)() }
		if usual, isKnown := o.core.Launchers.Usual(); isKnown {
			return playIn(usual)
		}
		return offered{window: o.askLauncher(playIn)}
	}
}

// playIn says everything before the launcher opens, because it opens in front of Elo and takes the
// focus. What comes after would only be seen when the game ends.
func (o operations) playIn(chosen launcher.Launcher, name instance.Name) tea.Cmd {
	return func() tea.Msg {
		// Without a description, there is no version to tell, nor a loader to install.
		described, _ := o.core.Library.Find(name)
		release := o.core.Library.LoaderVersion(name)
		installation := o.core.Loaders.Plan(described.Target(), release, chosen)
		game := o.core.Loaders.Game(described.Target(), release, chosen)
		var before func(tea.Cmd) tea.Cmd
		whatToDo := explain.WhatToChoose(described.Target(), release, o.core.Launchers.ProfileOf(chosen), o.text.Launchers)
		if installation.IsNeeded() {
			whatToDo = explain.LoaderToInstall(installation, o.text.Launchers)
			before = o.installFirst(installation)
		}
		explanation := explain.UserStarts(chosen, described.Target(), whatToDo, o.text.Launchers)
		if o.core.Launchers.CanStart(chosen, game) {
			explanation = explain.GameStarts(chosen, described.Target(), o.text.Launchers)
		}
		play := o.askToActivate(name, activating{
			accept:      o.text.Interface.Play,
			explanation: explanation,
			before:      before,
			after:       func() tea.Msg { return o.openLauncher(chosen, game) },
		})
		missing := o.core.Launchers.MissingPermission(chosen)
		if !missing.IsMissing() {
			return play()
		}
		return o.askPermission(missing, play)
	}
}

func (o operations) askPermission(missing launcher.Permission, after tea.Cmd) tea.Msg {
	text := o.text.Launchers
	return asked{
		title:    text.Permission,
		question: text.CannotSee(missing.Launcher.Name, missing.Command),
		accept:   text.Allow,
		apply: func() tea.Msg {
			if err := o.core.Launchers.Grant(missing); err != nil {
				return failed{problem: err}
			}
			return after()
		},
	}
}

// installFirst activates only after the loader is there, and not after a cancellation.
func (o operations) installFirst(missing loader.Installation) func(tea.Cmd) tea.Cmd {
	text := o.text.Launchers
	return func(activate tea.Cmd) tea.Cmd {
		return o.work.watchAs(text.InstallingLoader(explain.LoaderName(missing.Target.Loader)), func(ctx context.Context, report func(addon.Progress)) tea.Msg {
			err := o.core.Loaders.Install(ctx, missing, func(stage loader.Stage) {
				report(addon.Progress{Name: explain.StageOfLoader(stage, text), Done: int(stage), Total: loader.Stages})
			})
			if err := errors.Join(err, ctx.Err()); err != nil {
				return failed{problem: err}
			}
			return activate()
		})
	}
}

func (o operations) openLauncher(chosen launcher.Launcher, game launcher.Game) tea.Msg {
	if err := o.core.Launchers.Play(chosen, game); err != nil {
		return failed{problem: err, advice: o.text.Launchers.StillActive}
	}
	return handedOver{}
}

func (o operations) changeLauncher() tea.Msg {
	return offered{window: o.askLauncher(func(chosen launcher.Launcher) tea.Msg {
		return finished{notice: o.text.Launchers.Chosen(chosen.Name)}
	})}
}

// askLauncher makes the window that asks for a launcher, and then goes on with the answer.
func (o operations) askLauncher(after func(launcher.Launcher) tea.Msg) overlay {
	text, installed := o.text.Launchers, o.core.Launchers.Installed()
	another := newLauncherForm(o.text, o, after)
	if len(installed) == 0 {
		another.introduction = text.NoneFound + "\n\n" + another.introduction
		return another
	}
	options := append(o.launcherItems(installed), widget.Item{Title: text.Another})
	return newDetailedPicker(text.Which, options, 0, func(position int) response {
		if position == len(installed) {
			return response{overlay: another}
		}
		return response{operation: o.chooseLauncher(installed[position].Path, after)}
	})
}

// launcherItems tells where the ones are that the menu of the system does not have, because
// there may be more than one copy.
func (o operations) launcherItems(launchers []launcher.Launcher) []widget.Item {
	items := make([]widget.Item, len(launchers))
	for i, found := range launchers {
		items[i].Title = found.Name
		if !found.IsInMenu {
			items[i].Detail = shortPath(found.Path)
		}
	}
	return items
}

func (o operations) chooseLauncher(path string, after func(launcher.Launcher) tea.Msg) tea.Cmd {
	choose := func() tea.Msg {
		chosen, err := o.core.Launchers.Choose(path)
		if err != nil {
			return failed{problem: err}
		}
		return after(chosen)
	}
	return func() tea.Msg {
		found, err := o.core.Launchers.Find(path)
		if err != nil {
			return failed{problem: err}
		}
		if o.core.Launchers.StartsHere(found) {
			return choose()
		}
		// Saved only with a folder, or Play would open a launcher that does not see the instance.
		return offered{window: o.askFolder(found, func(string) tea.Msg { return choose() })}
	}
}
