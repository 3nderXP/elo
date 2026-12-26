package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
)

// launcherOpened tells what to do in the program that is now in front of Elo.
type launcherOpened struct{ heading, advice string }

// play activates an instance and opens the launcher, where the user starts the game.
func (o operations) play(name instance.Name) tea.Cmd {
	return func() tea.Msg {
		playIn := func(chosen launcher.Launcher) tea.Msg { return o.playIn(chosen, name)() }
		if usual, isKnown := o.core.Launchers.Usual(); isKnown {
			return playIn(usual)
		}
		return offered{window: o.askLauncher(playIn)}
	}
}

func (o operations) playIn(chosen launcher.Launcher, name instance.Name) tea.Cmd {
	return o.askToActivate(name, activating{
		accept:      o.text.Interface.Play,
		explanation: o.text.Launchers.OpensAfter(chosen.Name),
		after:       func() tea.Msg { return o.openLauncher(chosen, name) },
	})
}

func (o operations) openLauncher(chosen launcher.Launcher, name instance.Name) tea.Msg {
	text := o.text.Launchers
	if err := o.core.Launchers.Open(chosen); err != nil {
		return failed{problem: err, advice: text.StillActive}
	}
	// Without a description, the advice does not have the version.
	described, _ := o.core.Library.Find(name)
	return launcherOpened{
		heading: text.Opened(chosen.Name),
		advice:  explain.WhatToChoose(described.Target(), o.core.Library.LoaderVersion(name), text),
	}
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
		another.introduction = text.NoneFound
		return another
	}
	var names []string
	for _, found := range installed {
		names = append(names, found.Name)
	}
	return newPicker(text.Which, append(names, text.Another), 0, func(position int) response {
		if position == len(installed) {
			return response{overlay: another}
		}
		return response{operation: o.chooseLauncher(installed[position].Path, after)}
	})
}

func (o operations) chooseLauncher(path string, after func(launcher.Launcher) tea.Msg) tea.Cmd {
	return func() tea.Msg {
		chosen, err := o.core.Launchers.Choose(path)
		if err != nil {
			return failed{problem: err}
		}
		return after(chosen)
	}
}
