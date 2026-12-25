package tui

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/replica"
)

// minecraftFound tells what can be copied, before the questions about the copy.
type minecraftFound struct{ found replica.Found }

func (o operations) findInMinecraft() tea.Msg {
	found, err := o.core.Replicas.FindInMinecraft()
	if err != nil {
		return failed{problem: err}
	}
	return minecraftFound{found: found}
}

func (o operations) capture(nameText string, chosen replica.Choice, found replica.Found) tea.Cmd {
	notes := explain.LeftBehind(found, chosen.IncludesUnknown, o.text.Replicas)
	return o.askToCopy(nameText, notes, func(name instance.Name) (replica.Replica, error) {
		chosen.Name = name
		return o.core.Replicas.PlanFromMinecraft(chosen)
	})
}

func (o operations) duplicate(original instance.Name, nameText string) tea.Cmd {
	return o.askToCopy(nameText, "", func(name instance.Name) (replica.Replica, error) {
		return o.core.Replicas.PlanDuplicate(original, name)
	})
}

func (o operations) askToCopy(nameText, notes string, plan func(instance.Name) (replica.Replica, error)) tea.Cmd {
	return func() tea.Msg {
		name, err := instance.ParseName(nameText)
		if err != nil {
			return failed{problem: err}
		}
		planned, err := plan(name)
		if err != nil {
			return failed{problem: err}
		}
		text := o.text.Replicas
		lines := []string{text.Confirm(nameText, text.Size(planned.Size())), "", explain.Replica(planned, text)}
		if notes != "" {
			lines = append(lines, "", notes)
		}
		return asked{
			title:    nameText,
			question: strings.Join(append(lines, "", text.OriginalsStay), "\n"),
			accept:   o.text.Interface.Create,
			apply:    o.copy(planned),
		}
	}
}

func (o operations) copy(planned replica.Replica) tea.Cmd {
	return o.work.watchAs(o.text.Replicas.Copying, func(ctx context.Context, report func(addon.Progress)) tea.Msg {
		if err := planned.Apply(ctx, report); err != nil {
			return failed{problem: err}
		}
		return finished{notice: o.text.Instances.Created(string(planned.Name)), created: planned.Name}
	})
}
