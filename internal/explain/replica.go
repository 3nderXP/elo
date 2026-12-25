package explain

import (
	"strings"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/replica"
)

// Replica lists what a copy will have.
func Replica(planned replica.Replica, text i18n.ReplicaMessages) string {
	lines := []string{text.Contents}
	for _, item := range planned.Items {
		lines = append(lines, "  "+text.Item(item.Path, item.Files, text.Size(item.Size)))
	}
	return strings.Join(lines, "\n")
}

// LeftBehind tells what stays only in .minecraft, or "" when everything goes.
func LeftBehind(found replica.Found, includesUnknown bool, text i18n.ReplicaMessages) string {
	var notes []string
	if len(found.Unknown) > 0 && !includesUnknown {
		var paths []string
		for _, item := range found.Unknown {
			paths = append(paths, item.Path)
		}
		notes = append(notes, text.Unknown(paths))
	}
	if len(found.Shared) > 0 {
		notes = append(notes, text.Shared(found.Shared))
	}
	return strings.Join(notes, "\n")
}
