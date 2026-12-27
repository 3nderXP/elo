package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/update"
)

// Program is what changes Elo itself.
type Program struct {
	// IsInstalled is false in a program that a developer built, which cannot change itself.
	IsInstalled  bool
	Installation update.Installation
	Updater      update.Updater
	Desktop      update.Desktop
	// Restart puts the version in use in the place of this process.
	Restart func() error
}

type (
	newerFound struct{ version update.Version }
	updated    struct{}
	removed    struct{ farewell string }
	// openedAgain means that another window has Elo, so this one closes.
	openedAgain struct{}
)

// lookForNewer says nothing when it fails, because nobody asked for it.
func (o operations) lookForNewer() tea.Msg {
	if !o.core.Program.IsInstalled {
		return nil
	}
	_ = o.core.Program.Updater.Look(context.Background(), time.Now())
	return o.recallNewer()
}

// recallNewer tells what the last answer said, because a new one may take long or never come.
func (o operations) recallNewer() tea.Msg {
	if !o.core.Program.IsInstalled {
		return nil
	}
	version, err := o.core.Program.Updater.Newer()
	if err != nil || version == "" {
		return nil
	}
	return newerFound{version: version}
}

func (o operations) updateProgram(current string) tea.Cmd {
	return func() tea.Msg {
		planned, err := o.core.Program.Updater.Plan(o.work.context, "")
		if err != nil {
			return failed{problem: err}
		}
		text, version := o.text.Program, string(planned.Version)
		if planned.IsInUse {
			return finished{notice: text.UpToDate(current)}
		}
		return asked{
			title:    text.Update,
			question: text.ConfirmUpdate(current, version) + "\n\n" + text.RestartsAfter,
			accept:   text.Update,
			apply: o.work.watch(func(ctx context.Context, _ func(addon.Progress)) tea.Msg {
				if err := planned.Apply(ctx); err != nil {
					return failed{problem: err}
				}
				return updated{}
			}),
		}
	}
}

func (o operations) uninstallProgram() tea.Msg {
	question := o.askToUninstall(false)
	if removal, isQuestion := question.(asked); isQuestion {
		removal.another = alternative{label: o.text.Program.DeleteEverything, ask: func() tea.Msg { return o.askToUninstall(true) }}
		return removal
	}
	return question
}

// askToUninstall deletes the instances too in a purge.
func (o operations) askToUninstall(purges bool) tea.Msg {
	home, text := string(o.core.Home), o.text.Program
	removal, err := o.core.Program.Installation.PlanRemoval(o.core.Home, purges, o.core.Program.Desktop)
	if err != nil {
		return failed{problem: err}
	}
	question := asked{
		title:       text.Uninstall,
		question:    text.ConfirmUninstall(home),
		accept:      text.Uninstall,
		destructive: true,
		apply:       o.uninstall(removal, text.Uninstalled(home)),
	}
	if removal.DeletesData {
		question.question, question.accept = text.ConfirmPurge(home), text.DeleteEverything
		question.apply = o.uninstall(removal, text.Purged)
	}
	return question
}

func (o operations) uninstall(removal update.Removal, farewell string) tea.Cmd {
	return func() tea.Msg {
		if err := o.core.Links.GiveBack(); err != nil {
			return failed{problem: err}
		}
		if _, err := removal.Apply(); err != nil {
			return failed{problem: err}
		}
		return removed{farewell: farewell}
	}
}
