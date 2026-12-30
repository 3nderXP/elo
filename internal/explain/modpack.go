package explain

import (
	"fmt"
	"strings"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/modpack"
)

// PackUpdate lists the addons that change, and only counts the other files.
func PackUpdate(planned modpack.Update, text i18n.UpdateMessages) string {
	var groups []string
	for _, group := range []struct {
		fate  modpack.Fate
		title string
	}{
		{modpack.Added, text.PackAdded},
		{modpack.Replaced, text.PackReplaced},
		{modpack.TurnedOn, text.PackTurnedOn},
		{modpack.Removed, text.PackRemoved},
		{modpack.StaysOut, text.PackStaysOut},
	} {
		if lines := changesWith(planned, group.fate, text); len(lines) > 0 {
			groups = append(groups, fmt.Sprintf("%s: %d\n  %s", group.title, planned.Count(group.fate), strings.Join(lines, "\n  ")))
		}
	}
	return strings.Join(groups, "\n")
}

func changesWith(planned modpack.Update, fate modpack.Fate, text i18n.UpdateMessages) []string {
	var lines []string
	others := 0
	for _, change := range planned.Changes {
		if change.Fate != fate {
			continue
		}
		if !change.IsAddon {
			others++
			continue
		}
		lines = append(lines, change.Name)
	}
	if others > 0 {
		lines = append(lines, text.PackSettings(others))
	}
	return lines
}

// PackWarnings tells what stays as the user left it, and what could not be compared.
func PackWarnings(planned modpack.Update, text i18n.UpdateMessages) []string {
	var warnings []string
	if !planned.KnowsInstalled {
		warnings = append(warnings, text.PackUnknown)
	}
	if pinned := planned.With(modpack.KeptPinned); len(pinned) > 0 {
		warnings = append(warnings, text.Pinned(namesOf(pinned)))
	}
	if kept := planned.With(modpack.KeptOwn); len(kept) > 0 {
		lines := []string{text.PackKeepsAll}
		for _, change := range kept {
			lines = append(lines, "  "+change.Path)
		}
		warnings = append(warnings, strings.Join(lines, "\n"))
	}
	if planned.Pack.Target != planned.Installed.Target {
		warnings = append(warnings, text.PackGame(string(planned.Pack.Target.Version), string(planned.Pack.Target.Loader)))
	}
	return warnings
}

func namesOf(changes []modpack.Change) []string {
	names := make([]string, len(changes))
	for i, change := range changes {
		names[i] = change.Name
	}
	return names
}

// KeptByPack is empty where nothing was in the way. A modpack may have hundreds of files, so only
// the first names are there.
func KeptByPack(planned modpack.Installation, text i18n.ModpackMessages) string {
	const most = 8
	names := planned.Kept()
	if len(names) == 0 {
		return ""
	}
	listed := strings.Join(names[:min(most, len(names))], ", ")
	if left := len(names) - most; left > 0 {
		listed += fmt.Sprintf(", +%d", left)
	}
	return text.Kept(listed)
}
