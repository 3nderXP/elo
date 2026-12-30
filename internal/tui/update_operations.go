package tui

import (
	"cmp"
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/modpack"
)

// findUpdates opens a window with what can be updated.
func (o operations) findUpdates(name instance.Name) tea.Cmd {
	return o.lookForUpdates(name, func(ctx context.Context, updates addon.Updates) tea.Msg {
		if len(updates.Available) == 0 {
			return finished{heading: o.text.Updates.UpToDate, notice: cmp.Or(o.whatStays(updates), string(name))}
		}
		_, left, err := updates.PlanSafe(ctx, false)
		if err != nil {
			return failed{problem: err}
		}
		chosen := map[addon.Key]bool{}
		for _, update := range updates.Available {
			chosen[update.Current.Key] = true
		}
		for _, update := range left {
			delete(chosen, update.Current.Key)
		}
		return offered{window: newUpdatesWindow(o, updates, chosen)}
	})
}

func (o operations) lookForUpdates(name instance.Name, use func(context.Context, addon.Updates) tea.Msg) tea.Cmd {
	return o.work.watchAs(o.text.Updates.Searching, func(ctx context.Context, report func(addon.Progress)) tea.Msg {
		report(addon.Progress{Name: string(name), Total: 1})
		updates, err := o.core.Addons.FindUpdates(ctx, name, "", report)
		if err != nil {
			return failed{problem: err}
		}
		return use(ctx, updates)
	})
}

func (o operations) whatStays(updates addon.Updates) string {
	var lines []string
	if len(updates.Pinned) > 0 {
		lines = append(lines, o.text.Updates.Pinned(explain.Names(updates.Pinned)))
	}
	if len(updates.Modified) > 0 {
		lines = append(lines, o.text.Updates.Modified(explain.Names(updates.Modified)))
	}
	if len(updates.Off) > 0 {
		lines = append(lines, o.text.Updates.Off(explain.Names(updates.Off)))
	}
	return strings.Join(lines, "\n")
}

// updateOne updates an addon that solves a problem.
func (o operations) updateOne(name instance.Name, key addon.Key) tea.Cmd {
	return o.lookForUpdates(name, func(ctx context.Context, updates addon.Updates) tea.Msg {
		update, found := updates.Find(string(key))
		if !found {
			return finished{heading: o.text.Interface.Problem, notice: o.text.Errors.NoUpdate(key.Project())}
		}
		return o.askToUpdate(ctx, updates, []addon.Upgrade{update}, nil)
	})
}

// update comes back to the window when the user does not accept.
func (o operations) update(updates addon.Updates, chosen []addon.Upgrade, window overlay) tea.Cmd {
	return func() tea.Msg { return o.askToUpdate(o.work.context, updates, chosen, offer(window)) }
}

func (o operations) askToUpdate(ctx context.Context, updates addon.Updates, chosen []addon.Upgrade, dismiss tea.Cmd) tea.Msg {
	plan, err := updates.Plan(ctx, chosen)
	if err != nil {
		return failed{problem: err}
	}
	if collisions := plan.Collisions(); len(collisions) > 0 {
		return failed{problem: addon.CollisionError{Files: collisions}}
	}
	name := string(updates.Instance)
	return asked{
		title:       name,
		question:    strings.Join(append([]string{o.text.Updates.Confirm(len(plan.Steps), name)}, o.describePlan(plan)...), "\n\n"),
		accept:      o.text.Workshop.Update,
		destructive: len(plan.Problems) > 0,
		dismiss:     dismiss,
		apply: o.work.watch(func(ctx context.Context, report func(addon.Progress)) tea.Msg {
			if err := plan.Apply(ctx, report); err != nil {
				return failed{problem: err}
			}
			return finished{
				heading:   o.text.Workshop.Updated(len(plan.Steps)),
				notice:    o.text.Updates.SettingsKept + " " + o.text.Workshop.CanUndo,
				installed: keysOf(plan.Steps),
			}
		}),
	}
}

func (o operations) pin(name instance.Name, chosen addon.Installed) tea.Cmd {
	notice := o.text.Updates.PinnedNow(chosen.Name, chosen.ReleaseNumber)
	if chosen.IsPinned {
		notice = o.text.Updates.UnpinnedNow(chosen.Name)
	}
	return attempt(func() error { return o.core.Addons.PinRecord(name, chosen.Key, !chosen.IsPinned) }, notice)
}

// updatePack looks for a newer version of the modpack, or uses a file.
func (o operations) updatePack(order modpack.UpdateOrder) tea.Cmd {
	return o.work.watchAs(o.text.Updates.Searching, func(ctx context.Context, report func(addon.Progress)) tea.Msg {
		report(addon.Progress{Name: o.core.Library.ModpackName(order.Instance), Total: 1})
		pack, discard, found, err := o.core.Modpacks.FetchUpdate(ctx, order)
		o.work.discard = discard
		if err != nil {
			discard()
			return failed{problem: err}
		}
		if !found {
			discard()
			return o.explainNewestPack(order.Instance)
		}
		return o.askToUpdatePack(ctx, packUpdate{instance: order.Instance, pack: pack, discard: discard})
	})
}

func (o operations) explainNewestPack(name instance.Name) tea.Msg {
	installed, err := o.core.Library.Describe(name)
	if err != nil {
		return failed{problem: err}
	}
	return finished{notice: o.text.Updates.PackUpToDate(installed.Modpack, installed.Version)}
}

// packUpdate is a modpack that is ready to be compared with the installed one.
type packUpdate struct {
	instance instance.Name
	pack     modpack.Pack
	discard  func()
	// replacesOwn gives up what the user changed.
	replacesOwn bool
}

func (o operations) askToUpdatePack(ctx context.Context, update packUpdate) tea.Msg {
	planned, err := o.core.Modpacks.PlanUpdate(ctx, update.instance, update.pack, update.replacesOwn)
	if err != nil {
		update.discard()
		return failed{problem: err}
	}
	question := asked{
		title:       planned.Pack.Name,
		question:    o.describePackUpdate(planned, update.replacesOwn),
		accept:      o.text.Workshop.Update,
		destructive: update.replacesOwn,
		dismiss:     func() tea.Msg { update.discard(); return nil },
		apply: o.work.watch(func(ctx context.Context, report func(addon.Progress)) tea.Msg {
			defer update.discard()
			if err := planned.Apply(ctx, report); err != nil {
				return failed{problem: err}
			}
			return finished{notice: o.packUpdated(planned)}
		}),
	}
	if planned.Count(modpack.KeptOwn) > 0 {
		update.replacesOwn = true
		question.another = alternative{
			label: o.text.Workshop.UsePackFiles,
			ask:   func() tea.Msg { return o.askToUpdatePack(o.work.context, update) },
		}
	}
	return question
}

func (o operations) describePackUpdate(planned modpack.Update, replacesOwn bool) string {
	text := o.text.Updates
	parts := []string{
		text.PackPlan(planned.Pack.Name, planned.Installed.Version, planned.Pack.Version),
		explain.PackUpdate(planned, text),
	}
	for _, warning := range explain.PackWarnings(planned, text) {
		parts = append(parts, "▲ "+warning)
	}
	if replacesOwn {
		parts = append(parts, "▲ "+text.PackReplaces)
	}
	if planned.Pack.Changelog != "" {
		parts = append(parts, text.WhatsNew(planned.Pack.Name, planned.Pack.Version)+"\n\n"+planned.Pack.Changelog)
	}
	return strings.Join(parts, "\n\n")
}

func (o operations) packUpdated(planned modpack.Update) string {
	pack, text := planned.Pack, o.text.Modpacks
	notice := o.text.Updates.PackUpdated(pack.Name, pack.Version) + " " + o.text.Workshop.CanUndo
	if found, err := o.core.Library.Find(planned.Instance); err == nil && found.Active && planned.ChangesLinks() {
		notice += "\n" + text.ActivateAgain(string(planned.Instance))
	}
	if pack.LoaderVersion != planned.Installed.LoaderVersion {
		notice += "\n" + explain.LoaderOfModpack(pack.Target, pack.LoaderVersion, text)
	}
	return notice + o.warningAfter(planned.Instance)
}
