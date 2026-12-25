package explain

import (
	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
)

// Dependencies tells what leaves together with an addon, and why the rest stays.
func Dependencies(removal addon.Removal, messages i18n.Messages) []string {
	text := messages.Addons
	var lines []string
	if len(removal.Unused) > 0 {
		lines = append(lines, text.AlsoLeave(Names(removal.Unused)))
	}
	for _, kept := range removal.Kept {
		if kept.Problem != nil {
			lines = append(lines, text.KeptOrphan(Error(kept.Problem, messages)))
			continue
		}
		lines = append(lines, text.StillUsed(kept.Record.Name, kept.UsedBy))
	}
	return lines
}
