package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
)

func (a App) newCheckAddonsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "check <instance>",
		Short: a.Messages.Commands.CheckAddons.Summary,
		Long:  a.Messages.Commands.CheckAddons.Details,
		Args:  requireAll("<instance>"),
		RunE: func(_ *cobra.Command, args []string) error {
			return a.checkAddons(args[0])
		},
	}
}

func (a App) checkAddons(nameText string) error {
	name, err := instance.ParseName(nameText)
	if err != nil {
		return err
	}
	findings, err := a.addons().Check(name)
	if err != nil {
		return err
	}
	if len(findings) == 0 {
		a.inform(a.Messages.Problems.None)
		return nil
	}
	a.showFindings(findings)
	a.inform(a.Messages.Problems.HowToLeave(string(name)))
	if count := addon.CountSerious(findings); count > 0 {
		return problemsFoundError{count: count}
	}
	return nil
}

func (a App) showFindings(findings []addon.Finding) {
	text := a.Messages.Problems
	for _, finding := range findings {
		tell := a.inform
		if finding.IsSerious() {
			tell = a.warn
		}
		tell(explain.Finding(finding, text))
		for _, way := range explain.WaysOut(finding, text) {
			fmt.Fprintln(a.Console.Stderr, "  "+way)
		}
	}
}

// warnProblems does not get in the way of what the user asked for.
func (a App) warnProblems(name instance.Name) {
	findings, _ := a.addons().Check(name)
	if count := addon.CountSerious(findings); count > 0 {
		a.warn(a.Messages.Problems.BeforeOpening(count, string(name)))
		a.inform(a.Messages.Problems.HowToCheck(string(name)))
	}
}
