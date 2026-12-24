package explain

import (
	"cmp"

	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/link"
)

// ActivationQuestion returns what the user must accept before an activation, or ""
// when it changes nothing the user has.
func ActivationQuestion(activation link.Activation, text i18n.InstanceMessages) string {
	deleted := activation.Deletes()
	if len(deleted) > 0 {
		return text.ConfirmReplacement(string(activation.Name), deleted)
	}
	switch activation.Previous {
	case activation.Name:
		return ""
	case "":
		return text.ConfirmActivation(string(activation.Name))
	}
	return text.ConfirmSwitch(string(activation.Previous), string(activation.Name))
}

func Original(original link.Original, text i18n.OriginalMessages) string {
	known := map[link.Original]string{
		"":            "-",
		link.BackedUp: text.BackedUp,
		link.Absent:   text.Absent,
		link.Removed:  text.Removed,
	}
	return cmp.Or(known[original], string(original))
}

func State(state link.State, text i18n.StateMessages) string {
	return map[link.State]string{
		link.Linked:           text.Linked,
		link.BrokenLink:       text.BrokenLink,
		link.DivergentLink:    text.DivergentLink,
		link.MissingLink:      text.MissingLink,
		link.InstanceMismatch: text.InstanceMismatch,
		link.ExternalLink:     text.ExternalLink,
		link.RealDirectory:    text.RealDirectory,
		link.Unmanaged:        text.Unmanaged,
		link.Rewritten:        text.Rewritten,
		link.Shared:           text.Shared,
	}[state]
}
