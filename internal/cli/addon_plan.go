package cli

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/lineup"
)

// showPlan has a row for each addon that changes, or that the user asked for.
func (a App) showPlan(title string, plan addon.Plan) {
	text := a.Messages.Addons
	a.Console.Stdout.head(title)
	shown := table{hasRule: true, columns: []column{
		{text.KindColumn, 12}, {text.NameColumn, 34}, {a.Messages.Updates.CurrentColumn, 30}, {text.VersionColumn, 30},
		{text.TypeColumn, 12}, {text.ActionColumn, 18},
	}}
	for _, step := range plan.Steps {
		kind := tag(text.Dependency, faint)
		if step.IsRequested {
			kind = tag(text.Requested, naming)
		}
		shown.add(kind, plain(step.Name), plain(cmp.Or(step.Previous.ReleaseNumber, nothing)), plain(step.ReleaseNumber),
			tag(string(step.File.Type), news), tag(explain.AddonAction(step.Action, a.Messages), toneOfAction(step.Action)))
	}
	a.Console.Stdout.show(shown)
	fmt.Fprintln(a.Console.Stdout)
}

// warnAbout tells what would not work, and what could not be checked.
func (a App) warnAbout(problems []lineup.Problem, unverified []string) {
	if len(unverified) > 0 {
		a.inform(a.Messages.Updates.Unverified(unverified))
	}
	if len(problems) > 0 {
		a.warn(a.Messages.Problems.WouldHave + "\n  " + strings.Join(explain.Problems(problems, a.Messages.Problems), "\n  "))
	}
}

type acceptance struct {
	force     bool
	assumeYes bool
}

// confirmDespite asks twice when something would stop working. --yes does not answer that.
func (a App) confirmDespite(isRisky bool, question string, accepted acceptance, cancelled string) error {
	if isRisky && !accepted.force {
		if accepted.assumeYes || !a.Console.Input.IsTerminal() {
			return wouldBreakError{}
		}
		if err := a.confirm(a.Messages.Problems.ConfirmAnyway, false, cancelled); err != nil {
			return err
		}
	}
	return a.confirm(question, accepted.assumeYes, cancelled)
}

func (a App) applyPlan(ctx context.Context, plan addon.Plan) error {
	ctx, stop := stopWhenAsked(ctx)
	defer stop()

	text := a.Messages.Addons
	err := plan.Apply(ctx, a.progressReporter(text.Downloading))
	a.endProgress()
	if err != nil {
		return err
	}
	for _, step := range plan.Steps {
		switch step.Action {
		case addon.Reuse:
			a.warn(text.Reused(step.File.Name))
		case addon.Download:
			a.succeed(text.Installed(step.Name, step.File.Name))
		case addon.Replace:
			a.succeed(a.Messages.Updates.Updated(step.Name, step.ReleaseNumber))
		case addon.TurnOff:
			a.succeed(a.Messages.Switch.TurnedOff([]string{step.Name}))
		case addon.TurnOn:
			a.succeed(a.Messages.Switch.TurnedOn([]string{step.Name}))
		}
	}
	return nil
}
