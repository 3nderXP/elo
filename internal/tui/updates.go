package tui

import (
	"cmp"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/i18n"
)

const detailsButton = "details"

// updatesList lets the user choose what to update. What works together is already chosen.
type updatesList struct {
	text   i18n.Messages
	run    operations
	found  addon.Updates
	chosen map[addon.Key]bool
}

func newUpdatesWindow(run operations, found addon.Updates, chosen map[addon.Key]bool) *listing {
	return &listing{
		heading: run.text.Workshop.UpdateAddons,
		content: &updatesList{text: run.text, run: run, found: found, chosen: chosen},
	}
}

func (u *updatesList) records() []record {
	records := make([]record, len(u.found.Available))
	for i, update := range u.found.Available {
		records[i] = record{
			name: update.Current.Name, state: explain.Verdict(update, u.text.Updates),
			detail: cmp.Or(update.Current.ReleaseNumber, "-") + " " + openSymbol + " " + update.Release.Number,
		}
	}
	return records
}

func (u *updatesList) isMarked(position int) bool {
	return u.chosen[u.found.Available[position].Current.Key]
}

func (u *updatesList) mark(position int) {
	key := u.found.Available[position].Current.Key
	u.chosen[key] = !u.chosen[key]
}

func (u *updatesList) selected() []addon.Upgrade {
	var selected []addon.Upgrade
	for _, update := range u.found.Available {
		if u.chosen[update.Current.Key] {
			selected = append(selected, update)
		}
	}
	return selected
}

func (u *updatesList) details(position int) string {
	update, text := u.found.Available[position], u.text.Updates
	var lines []string
	if update.TurnsOn() {
		lines = append(lines, text.TurnsOn(update.Current.Name))
	}
	if update.Current.Origin == addon.FromModpack {
		lines = append(lines, u.text.Workshop.WaitsForModpack)
	}
	if len(update.Others) > 0 {
		lines = append(lines, text.With(update.Current.Name, stepsInWords(update.Others)))
	}
	lines = append(lines, explain.WhatBreaks(update, u.text)...)
	if update.IsUnverified {
		lines = append(lines, u.text.Workshop.Unverified)
	}
	return strings.Join(lines, "\n")
}

func stepsInWords(steps []addon.Step) []string {
	words := make([]string, len(steps))
	for i, step := range steps {
		words[i] = step.Name + " " + step.ReleaseNumber
	}
	return words
}

func (u *updatesList) buttons(int) []button {
	news := button{id: detailsButton, label: u.text.Workshop.WhatsNew}
	count := len(u.selected())
	if count == 0 {
		return []button{news}
	}
	return []button{{id: acceptButton, symbol: repeatSymbol, label: u.text.Workshop.UpdateChosen(count), weight: primary}, news}
}

func (u *updatesList) choose(button string, position int, open *listing) response {
	switch button {
	case acceptButton:
		return response{overlay: open, operation: u.run.update(u.found, u.selected(), open)}
	case detailsButton:
		return response{overlay: u.news(u.found.Available[position], open)}
	}
	return response{overlay: open}
}

// news shows what the author wrote, and comes back to the list.
func (u *updatesList) news(update addon.Upgrade, open *listing) *question {
	title := update.Current.Name + " " + update.Release.Number
	notice := newNotice(u.text, title, cmp.Or(update.Release.Changelog, u.text.Updates.NoNews))
	notice.buttons[0].label = u.text.Guide.Back
	notice.dismiss = offer(open)
	return notice
}
