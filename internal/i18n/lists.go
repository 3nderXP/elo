package i18n

import (
	"fmt"
	"strings"
)

const mostNames = 3

// listed puts each text on its own line.
func listed(texts []string) string { return "\n  " + strings.Join(texts, "\n  ") }

// few names only the first ones. more says how many are left.
func few(names []string, more string) string {
	if len(names) <= mostNames {
		return strings.Join(names, ", ")
	}
	return strings.Join(names[:mostNames], ", ") + " " + fmt.Sprintf(more, len(names)-mostNames)
}
