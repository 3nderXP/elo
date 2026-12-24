package tui

import (
	"context"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
)

// found answers a search. The search tells which one, because a newer may be waiting.
type found struct {
	search  addon.Search
	page    addon.Page
	problem error
}

func (o operations) search(search addon.Search) tea.Cmd {
	return func() tea.Msg {
		page, err := o.core.Addons.Search(context.Background(), search)
		return found{search: search, page: page, problem: err}
	}
}

func (o operations) install(order addon.Order) tea.Cmd {
	return func() tea.Msg {
		planned, err := o.core.Addons.PlanInstallation(context.Background(), order)
		if err != nil {
			return failed{problem: err}
		}
		if collisions := planned.Collisions(); len(collisions) > 0 {
			return failed{problem: addon.CollisionError{Files: collisions}}
		}
		name := planned.Steps[0].Name
		apply := watch(func(ctx context.Context, report func(addon.Progress)) tea.Msg {
			if err := planned.Apply(ctx, report); err != nil {
				return failed{problem: err}
			}
			return finished{notice: o.text.Browser.Installed(name, string(order.Instance))}
		})
		if !slices.ContainsFunc(planned.Steps, func(step addon.Step) bool { return step.Action != addon.Keep }) {
			return apply()
		}
		return asked{
			title:    name,
			question: o.text.Browser.ConfirmInstall(string(order.Instance)) + "\n\n" + o.describeSteps(planned.Steps),
			accept:   o.text.Browser.Install,
			apply:    apply,
		}
	}
}

func (o operations) describeSteps(steps []addon.Step) string {
	lines := make([]string, len(steps))
	for i, step := range steps {
		lines[i] = step.Name + " " + step.ReleaseNumber + " · " + explain.AddonAction(step.Action, o.text.Addons)
	}
	return strings.Join(lines, "\n")
}

func (o operations) removeAddon(name instance.Name, chosen addon.Installed) tea.Cmd {
	return func() tea.Msg {
		removal, err := o.planAddonRemoval(name, chosen)
		if err != nil {
			return failed{problem: err}
		}
		return asked{
			title:       chosen.Name,
			question:    o.removalQuestion(chosen, removal.Dependents),
			accept:      o.text.Interface.Remove,
			destructive: true,
			apply: func() tea.Msg {
				if err := removal.Apply(); err != nil {
					return failed{problem: err}
				}
				return o.offerCleanup(name, removal)
			},
		}
	}
}

// planAddonRemoval points to the file only when the question tells that its content
// cannot be downloaded again.
func (o operations) planAddonRemoval(name instance.Name, chosen addon.Installed) (addon.Removal, error) {
	if chosen.State == addon.Modified || chosen.State == addon.External {
		return o.core.Addons.PlanFileRemoval(name, chosen.File)
	}
	return o.core.Addons.PlanRecordRemoval(name, chosen.Key)
}

func (o operations) removalQuestion(chosen addon.Installed, dependents []addon.Record) string {
	question := o.text.Addons.ConfirmRemoval(chosen.Name)
	if chosen.State == addon.Modified {
		question = o.text.Workshop.ModifiedWarning + "\n\n" + question
	}
	if len(dependents) == 0 {
		return question
	}
	return o.text.Addons.Dependents(chosen.Name) + "\n" + namesOf(dependents) + "\n\n" + question
}

func namesOf(records []addon.Record) string {
	names := make([]string, len(records))
	for i, record := range records {
		names[i] = record.Name
	}
	return strings.Join(names, "\n")
}

// The removal is already done, so its result must not wait long for the provider.
const patienceAfterRemoval = 5 * time.Second

func (o operations) offerCleanup(name instance.Name, removal addon.Removal) tea.Msg {
	removed := finished{notice: o.text.Addons.Removed(removal.Record.Name)}
	if len(removal.Record.Dependencies) == 0 {
		return removed
	}
	ctx, cancel := context.WithTimeout(context.Background(), patienceAfterRemoval)
	defer cancel()
	cleanup, err := o.planCleanup(ctx, name)
	if err != nil || len(cleanup.Orphans) == 0 {
		return removed
	}
	question := o.cleanupQuestion(cleanup)
	question.question = removed.notice + "\n\n" + question.question
	return question
}

func (o operations) cleanUp(name instance.Name) tea.Cmd {
	return func() tea.Msg {
		cleanup, err := o.planCleanup(context.Background(), name)
		if err != nil {
			return failed{problem: err}
		}
		if len(cleanup.Orphans) == 0 {
			return finished{notice: o.text.Addons.NoOrphans}
		}
		return o.cleanupQuestion(cleanup)
	}
}

func (o operations) planCleanup(ctx context.Context, name instance.Name) (addon.Cleanup, error) {
	if err := o.core.Addons.CompleteDependencies(ctx, name); err != nil {
		return addon.Cleanup{}, err
	}
	return o.core.Addons.PlanCleanup(name)
}

func (o operations) cleanupQuestion(cleanup addon.Cleanup) asked {
	return asked{
		title:       o.text.Workshop.CleanUp,
		question:    o.text.Addons.Orphans + "\n" + namesOf(cleanup.Orphans),
		accept:      o.text.Interface.Remove,
		destructive: true,
		apply: func() tea.Msg {
			removed, err := cleanup.Apply()
			if err != nil {
				return failed{problem: err}
			}
			return finished{notice: o.text.Addons.OrphansRemoved(removed)}
		},
	}
}

func (o operations) adopt(name instance.Name, file addon.File) tea.Cmd {
	return func() tea.Msg {
		adoption, err := o.core.Addons.PlanAdoption(name, file)
		if err != nil {
			return failed{problem: err}
		}
		return asked{
			title:    file.Name,
			question: o.text.Workshop.ConfirmAdoption,
			accept:   o.text.Workshop.Adopt,
			apply:    attempt(adoption.Apply, o.text.Addons.Adopted(file.Name)),
		}
	}
}
