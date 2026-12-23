package tui

import (
	"errors"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

// Core is what the interface uses from the rest of Elo.
type Core struct {
	Home    storage.Home
	Library instance.Library
	Links   link.Manager
}

// operations are commands of Bubble Tea: they run outside the main loop, so the
// screen never freezes, and answer with one of the messages below.
type operations struct {
	core Core
	text i18n.Messages
}

type (
	loaded struct {
		instances []instance.Instance
		status    link.Status
		problem   error
	}
	setupNeeded struct{}
	// asked waits for the user to accept what was planned.
	asked struct {
		title       string
		question    string
		accept      string
		destructive bool
		apply       tea.Cmd
	}
	finished struct{ notice string }
	failed   struct{ problem error }
)

func (o operations) load() tea.Msg {
	instances, err := o.core.Library.List()
	if _, missing := errors.AsType[settings.NotInitializedError](err); missing {
		return setupNeeded{}
	}
	if err != nil {
		return loaded{problem: err}
	}
	status, err := o.core.Links.Status()
	return loaded{instances: instances, status: status, problem: err}
}

func attempt(work func() error, notice string) tea.Cmd {
	return func() tea.Msg {
		if err := work(); err != nil {
			return failed{problem: err}
		}
		return finished{notice: notice}
	}
}

func (o operations) initialize(minecraftPath string) tea.Cmd {
	return func() tea.Msg {
		path, err := settings.Initialize(o.core.Home, minecraftPath)
		if err != nil {
			return failed{problem: err}
		}
		return finished{notice: o.text.Setup.Initialized(path)}
	}
}

func (o operations) create(nameText string, version instance.MinecraftVersion, loader instance.Loader) tea.Cmd {
	return attempt(func() error {
		name, err := instance.ParseName(nameText)
		if err != nil {
			return err
		}
		return o.core.Library.Create(name, version, loader)
	}, o.text.Instances.Created(nameText))
}

func (o operations) activate(name instance.Name) tea.Cmd {
	return func() tea.Msg {
		activation, err := o.core.Links.PlanActivation(name, link.Backup)
		if err != nil {
			return failed{problem: err}
		}
		apply := attempt(activation.Apply, o.text.Instances.Activated(string(name)))
		question := explain.ActivationQuestion(activation, o.text.Instances)
		if len(activation.Ignored) > 0 {
			question += "\n\n" + o.text.Instances.IgnoredPaths(activation.Ignored)
		}
		if question == "" {
			return apply()
		}
		return asked{title: string(name), question: question, accept: o.text.Interface.Activate, apply: apply}
	}
}

func (o operations) deactivate() tea.Msg {
	reset, err := o.core.Links.PlanReset()
	if err != nil {
		return failed{problem: err}
	}
	if !reset.IsNeeded() {
		return finished{notice: o.text.Instances.NothingToReset}
	}
	return asked{
		title:    o.text.Interface.Deactivate,
		question: o.text.Instances.ConfirmReset,
		accept:   o.text.Interface.Deactivate,
		apply:    attempt(reset.Apply, o.text.Instances.Reset),
	}
}

func (o operations) remove(name instance.Name) tea.Cmd {
	return func() tea.Msg {
		question := asked{
			title:       string(name),
			question:    o.text.Interface.ConfirmRemoval(string(name)),
			accept:      o.text.Interface.Remove,
			destructive: true,
		}
		removal, err := o.core.Links.PlanRemoval(name)
		work := removal.Apply
		if _, active := errors.AsType[instance.ActiveError](err); active {
			question.question = o.text.Interface.ConfirmActiveRemoval(string(name))
			work = func() error { return o.resetAndRemove(name) }
			err = nil
		}
		if err != nil {
			return failed{problem: err}
		}
		question.apply = attempt(work, o.text.Instances.Removed(string(name)))
		return question
	}
}

func (o operations) resetAndRemove(name instance.Name) error {
	reset, err := o.core.Links.PlanReset()
	if err != nil {
		return err
	}
	if err := reset.Apply(); err != nil {
		return err
	}
	removal, err := o.core.Links.PlanRemoval(name)
	if err != nil {
		return err
	}
	return removal.Apply()
}
