package explain

import (
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
)

func Ownership(owner instance.Ownership, text i18n.FileMessages) string {
	switch owner {
	case instance.Own:
		return text.EachInstance
	case instance.Common:
		return text.AllInstances
	}
	return text.NotChosen
}
