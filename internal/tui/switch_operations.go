package tui

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
)

// turnOff asks once about everything that the game will not open anymore.
func (o operations) turnOff(name instance.Name, files ...addon.File) tea.Cmd {
	return func() tea.Msg {
		if err := o.completeRecords(name); err != nil {
			return failed{problem: err}
		}
		plan, err := o.core.Addons.PlanTurningOff(name, files...)
		if err != nil {
			return failed{problem: err}
		}
		text := o.text.Switch
		parts := []string{text.ConfirmOff(explain.Requested(plan))}
		if along := explain.Along(plan); len(along) > 0 {
			parts = append(parts, text.AlsoOff(along))
		}
		if risk := explain.WorldRisk(recordsOf(plan), text); risk != "" {
			parts = append(parts, "▲ "+risk)
		}
		return o.askToSwitch(plan, text.TurnOff, append(parts, o.describeRisks(plan.Problems, plan.Unverified)...))
	}
}

// turnOn also shows what the addon needs, and the version that it gets when the one that is there
// does not work.
func (o operations) turnOn(name instance.Name, files ...addon.File) tea.Cmd {
	return func() tea.Msg {
		plan, err := o.core.Addons.PlanTurningOn(o.work.context, name, files...)
		if err != nil {
			return failed{problem: err}
		}
		text := o.text.Switch
		parts := append([]string{text.ConfirmOn(explain.Requested(plan))}, o.describePlan(plan)...)
		if len(plan.Unsupported) > 0 {
			parts = append(parts, "▲ "+text.Unsupported(plan.Unsupported))
		}
		return o.askToSwitch(plan, text.TurnOn, parts)
	}
}

func (o operations) askToSwitch(plan addon.Plan, accept string, parts []string) tea.Msg {
	if collisions := plan.Collisions(); len(collisions) > 0 {
		return failed{problem: addon.CollisionError{Files: collisions}}
	}
	requested := explain.Requested(plan)
	notice := o.text.Switch.TurnedOff(requested)
	if accept == o.text.Switch.TurnOn {
		notice = o.text.Switch.TurnedOn(requested)
	}
	return asked{
		title:       string(plan.Instance),
		question:    strings.Join(parts, "\n\n"),
		accept:      accept,
		destructive: len(plan.Problems)+len(plan.Unsupported) > 0,
		apply: o.work.watch(func(ctx context.Context, report func(addon.Progress)) tea.Msg {
			if err := plan.Apply(ctx, report); err != nil {
				return failed{problem: err}
			}
			return finished{notice: notice + "\n" + o.text.Workshop.CanUndo + o.warningAfter(plan.Instance)}
		}),
	}
}

func recordsOf(plan addon.Plan) []addon.Record {
	records := make([]addon.Record, len(plan.Steps))
	for i, step := range plan.Steps {
		records[i] = step.Record
	}
	return records
}
