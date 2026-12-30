package explain

import (
	"slices"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
)

// Requested names what the user asked for in a plan.
func Requested(plan addon.Plan) []string {
	return namesWhere(plan, func(step addon.Step) bool { return step.IsRequested })
}

// Along names what changes only because of what the user asked for.
func Along(plan addon.Plan) []string {
	return namesWhere(plan, func(step addon.Step) bool { return !step.IsRequested })
}

func namesWhere(plan addon.Plan, isWanted func(addon.Step) bool) []string {
	var names []string
	for _, step := range plan.Steps {
		if isWanted(step) {
			names = append(names, step.Name)
		}
	}
	return names
}

// WorldRisk is empty when no mod leaves the game, because nothing else puts blocks in a world.
func WorldRisk(leaving []addon.Record, text i18n.SwitchMessages) string {
	if !slices.ContainsFunc(leaving, func(record addon.Record) bool { return record.File.Type == addon.Mod }) {
		return ""
	}
	return text.WorldWarning
}

// WhyOff is empty for an addon that is on.
func WhyOff(record addon.Record, text i18n.SwitchMessages) string {
	switch {
	case record.IsWaiting():
		return text.WaitsForGame(string(record.OffFor))
	case record.File.IsOff():
		return text.OffByYou
	}
	return ""
}
