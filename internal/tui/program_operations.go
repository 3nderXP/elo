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
)

// lookForNewer says nothing when it fails, because nobody asked for it.
func (o operations) lookForNewer() tea.Msg {
	if !o.core.Program.IsInstalled {
		return nil
	}
	version, err := o.core.Program.Updater.Newer(context.Background(), time.Now())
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
	home, program := o.core.Home, o.core.Program
	removal, err := program.Installation.PlanRemoval(home, false, program.Desktop)
	if err != nil {
		return failed{problem: err}
	}
	return asked{
		title:       o.text.Program.Uninstall,
		question:    o.text.Program.ConfirmUninstall(string(home)),
		accept:      o.text.Program.Uninstall,
		destructive: true,
		apply: func() tea.Msg {
			if err := o.core.Links.GiveBack(); err != nil {
				return failed{problem: err}
			}
			if _, err := removal.Apply(); err != nil {
				return failed{problem: err}
			}
			return removed{farewell: o.text.Program.Uninstalled(string(home))}
		},
	}
}
