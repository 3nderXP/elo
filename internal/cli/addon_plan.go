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
	fmt.Fprintf(a.Console.Stdout, "%s\n\n", title)
	columns := table{
		{text.KindColumn, 12}, {text.NameColumn, 34}, {a.Messages.Updates.CurrentColumn, 30}, {text.VersionColumn, 30},
		{text.TypeColumn, 12}, {text.ActionColumn, 18},
	}
	columns.writeHeader(a.Console.Stdout)
	columns.writeRule(a.Console.Stdout)
	for _, step := range plan.Steps {
		kind := text.Dependency
		if step.IsRequested {
			kind = text.Requested
		}
		columns.writeRow(a.Console.Stdout, kind, step.Name, cmp.Or(step.Previous.ReleaseNumber, "-"),
			step.ReleaseNumber, string(step.File.Type), explain.AddonAction(step.Action, text))
	}
	fmt.Fprintln(a.Console.Stdout)
}

// warnAbout tells what would not work, and what could not be checked.
func (a App) warnAbout(plan addon.Plan) {
	if len(plan.Unverified) > 0 {
		a.inform(a.Messages.Updates.Unverified(plan.Unverified))
	}
	if len(plan.Problems) > 0 {
		a.warn(a.Messages.Problems.WouldHave + "\n  " + a.problemLines(plan.Problems))
	}
}

func (a App) problemLines(problems []lineup.Problem) string {
	return strings.Join(explain.Problems(problems, a.Messages.Problems), "\n  ")
}

type acceptance struct {
	force     bool
	assumeYes bool
}

// confirmPlan asks twice when something would stop working. --yes does not answer that.
func (a App) confirmPlan(plan addon.Plan, question string, accepted acceptance, cancelled string) error {
	if len(plan.Problems) > 0 && !accepted.force {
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
			a.inform(text.Installed(step.Name, step.File.Name))
		case addon.Replace:
			a.inform(a.Messages.Updates.Updated(step.Name, step.ReleaseNumber))
		}
	}
	return nil
}
