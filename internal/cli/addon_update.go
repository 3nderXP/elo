package cli

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
)

const updateAddonsExamples = `  elo addons update fabric-1_21
  elo addons update fabric-1_21 sodium --changelog
  elo addons update fabric-1_21 --all`

type updateOptions struct {
	all            bool
	includeModpack bool
	channel        string
	showsNews      bool
	force          bool
	dryRun         bool
	assumeYes      bool
}

func (a App) newUpdateAddonsCommand() *cobra.Command {
	var options updateOptions
	command := &cobra.Command{
		Use:     "update <instance> [id-or-slug...]",
		Short:   a.Messages.Commands.UpdateAddons.Summary,
		Long:    a.Messages.Commands.UpdateAddons.Details,
		Example: updateAddonsExamples,
		Args:    requireFirst("<instance>"),
		RunE: func(command *cobra.Command, args []string) error {
			return a.updateAddons(command.Context(), args[0], args[1:], options)
		},
	}
	flags := command.Flags()
	flags.BoolVar(&options.all, "all", false, a.Messages.Flags.AllAddons)
	flags.BoolVar(&options.includeModpack, "include-modpack", false, a.Messages.Flags.IncludeModpack)
	flags.StringVar(&options.channel, "channel", "", a.Messages.Flags.Channel)
	flags.BoolVar(&options.showsNews, "changelog", false, a.Messages.Flags.Changelog)
	flags.BoolVar(&options.force, "force", false, a.Messages.Flags.AcceptProblems)
	flags.BoolVar(&options.dryRun, "dry-run", false, a.Messages.Flags.DryRun)
	flags.BoolVar(&options.assumeYes, "yes", false, a.Messages.Flags.Yes)
	return command
}

func (a App) updateAddons(ctx context.Context, nameText string, requested []string, options updateOptions) error {
	name, err := instance.ParseName(nameText)
	if err != nil {
		return err
	}
	channel, err := addon.ParseChannel(options.channel)
	if err != nil {
		return err
	}
	if options.all && len(requested) > 0 {
		return addonsOrAllError{}
	}
	updates, err := a.findUpdates(ctx, name, channel)
	if err != nil {
		return err
	}
	if options.all {
		return a.updateAll(ctx, updates, options)
	}
	if len(requested) == 0 {
		a.listUpdates(updates, options)
		return nil
	}
	chosen, err := choose(updates, requested)
	if err != nil {
		return err
	}
	plan, err := updates.Plan(ctx, chosen)
	if err != nil {
		return err
	}
	if options.showsNews {
		a.showNews(chosen)
	}
	return a.applyUpdates(ctx, plan, options)
}

func (a App) findUpdates(ctx context.Context, name instance.Name, channel addon.Channel) (addon.Updates, error) {
	ctx, stop := stopWhenAsked(ctx)
	defer stop()
	a.inform(a.Messages.Updates.Searching)
	updates, err := a.addons().FindUpdates(ctx, name, channel, a.progressReporter(a.Messages.Updates.Checking))
	a.endProgress()
	return updates, err
}

func choose(updates addon.Updates, requested []string) ([]addon.Upgrade, error) {
	var chosen []addon.Upgrade
	for _, idOrSlug := range requested {
		update, found := updates.Find(idOrSlug)
		if !found {
			return nil, noUpdateError{addon: idOrSlug}
		}
		chosen = append(chosen, update)
	}
	return chosen, nil
}

func (a App) updateAll(ctx context.Context, updates addon.Updates, options updateOptions) error {
	text := a.Messages.Updates
	a.tellWhatStays(updates)
	if len(updates.Available) == 0 {
		a.inform(text.UpToDate)
		return nil
	}
	plan, left, err := updates.PlanSafe(ctx, options.includeModpack)
	if err != nil {
		return err
	}
	a.explainLeft(left, options.includeModpack)
	if len(plan.Steps) == 0 {
		a.inform(text.NothingSafe)
		return nil
	}
	if options.showsNews {
		a.showNews(slices.DeleteFunc(slices.Clone(updates.Available), func(update addon.Upgrade) bool { return isIn(left, update) }))
	}
	return a.applyUpdates(ctx, plan, options)
}

func isIn(updates []addon.Upgrade, wanted addon.Upgrade) bool {
	return slices.ContainsFunc(updates, func(update addon.Upgrade) bool { return update.Current.Key == wanted.Current.Key })
}

func (a App) explainLeft(left []addon.Upgrade, includesModpack bool) {
	var waiting, breaking []string
	for _, update := range left {
		name := update.Current.Name + " " + update.Release.Number
		if update.Current.Origin == addon.FromModpack && !includesModpack {
			waiting = append(waiting, name)
			continue
		}
		breaking = append(breaking, name)
		breaking = append(breaking, explain.WhatBreaks(update, a.Messages)...)
	}
	if len(waiting) > 0 {
		a.inform(a.Messages.Updates.LeftToPack(waiting))
	}
	if len(breaking) > 0 {
		a.warn(a.Messages.Updates.LeftOut(breaking))
	}
}

func (a App) applyUpdates(ctx context.Context, plan addon.Plan, options updateOptions) error {
	text, name := a.Messages.Updates, string(plan.Instance)
	a.showPlan(text.Plan(name), plan)
	if collisions := plan.Collisions(); len(collisions) > 0 {
		return addon.CollisionError{Files: collisions}
	}
	a.warnAbout(plan.Problems, plan.Unverified)
	if options.dryRun {
		return nil
	}
	accepted := acceptance{force: options.force, assumeYes: options.assumeYes}
	if err := a.confirmDespite(len(plan.Problems) > 0, text.Confirm(len(plan.Steps), name), accepted, text.Cancelled); err != nil {
		return err
	}
	if err := a.applyPlan(ctx, plan); err != nil {
		return err
	}
	a.inform(text.SettingsKept)
	a.inform(a.Messages.Addons.CanUndo)
	return nil
}

func (a App) listUpdates(updates addon.Updates, options updateOptions) {
	text := a.Messages.Updates
	a.tellWhatStays(updates)
	if len(updates.Available) == 0 {
		a.inform(text.UpToDate)
		return
	}
	name := string(updates.Instance)
	fmt.Fprintf(a.Console.Stdout, "%s\n\n", text.Available(name, len(updates.Available)))
	columns := table{{a.Messages.Addons.NameColumn, 36}, {text.CurrentColumn, 28}, {text.NewColumn, 28}, {text.ResultColumn, 18}}
	columns.writeHeader(a.Console.Stdout)
	columns.writeRule(a.Console.Stdout)
	for _, update := range updates.Available {
		columns.writeRow(a.Console.Stdout, update.Current.Name, update.Current.ReleaseNumber,
			update.Release.Number, explain.Verdict(update, text))
	}
	fmt.Fprintln(a.Console.Stdout)
	for _, update := range updates.Available {
		a.explainUpdate(update)
	}
	if options.showsNews {
		a.showNews(updates.Available)
	}
	a.inform(text.HowToUpdate(name))
}

func (a App) tellWhatStays(updates addon.Updates) {
	if len(updates.Pinned) > 0 {
		a.inform(a.Messages.Updates.Pinned(explain.Names(updates.Pinned)))
	}
	if len(updates.Modified) > 0 {
		a.inform(a.Messages.Updates.Modified(explain.Names(updates.Modified)))
	}
	if len(updates.Off) > 0 {
		a.inform(a.Messages.Updates.Off(explain.Names(updates.Off)))
	}
}

func (a App) explainUpdate(update addon.Upgrade) {
	if update.TurnsOn() {
		a.inform(a.Messages.Updates.TurnsOn(update.Current.Name))
	}
	if len(update.Others) > 0 {
		var others []string
		for _, step := range update.Others {
			others = append(others, step.Name+" "+step.ReleaseNumber)
		}
		a.inform(a.Messages.Updates.With(update.Current.Name, others))
	}
	if reasons := explain.WhatBreaks(update, a.Messages); len(reasons) > 0 {
		a.warn(update.Current.Name + " " + update.Release.Number + "\n  " + strings.Join(reasons, "\n  "))
	}
	if update.IsUnverified {
		a.inform(a.Messages.Updates.Unverified([]string{update.Current.Name + " " + update.Release.Number}))
	}
}

func (a App) showNews(updates []addon.Upgrade) {
	for _, update := range updates {
		a.showChangelog(update.Current.Name, update.Release.Number, update.Release.Changelog)
	}
}

func (a App) showChangelog(name, version, changelog string) {
	text := a.Messages.Updates
	if changelog == "" {
		changelog = text.NoNews
	}
	fmt.Fprintf(a.Console.Stdout, "%s\n  %s\n\n", text.WhatsNew(name, version), strings.ReplaceAll(changelog, "\n", "\n  "))
}
