package explain

import (
	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/i18n"
)

// ChangeSummary names what a change did, such as "updated Sodium".
func ChangeSummary(summary history.Summary, text i18n.HistoryMessages) string {
	subjects := summary.Subjects
	switch summary.Action {
	case history.Install:
		return text.Installed(subjects)
	case history.Update:
		return text.Updated(subjects)
	case history.Remove:
		return text.Removed(subjects)
	case history.TurnOff:
		return text.TurnedOff(subjects)
	case history.TurnOn:
		return text.TurnedOn(subjects)
	case history.ChangeVersion:
		return text.VersionChanged(at(subjects, 0), at(subjects, 1))
	case history.UpdateModpack:
		return text.ModpackUpdated(at(subjects, 0), at(subjects, 1), at(subjects, 2))
	}
	return string(summary.Action)
}

// Reversal tells what the user should know before undoing a change.
func Reversal(reversal history.Reversal, text i18n.HistoryMessages) []string {
	var warnings []string
	if len(reversal.Restored) > 0 {
		warnings = append(warnings, text.Restored(reversal.Restored))
	}
	if len(reversal.Aside) > 0 {
		warnings = append(warnings, text.Aside(reversal.Aside))
	}
	if reversal.Action != history.Remove && reversal.Action != history.TurnOff {
		warnings = append(warnings, text.Worlds)
	}
	return warnings
}

// at does not trust a file that may have been edited by hand.
func at(texts []string, position int) string {
	if position >= len(texts) {
		return ""
	}
	return texts[position]
}
