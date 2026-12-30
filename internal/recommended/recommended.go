// Package recommended has the addons that Elo recommends, in the program and on the site.
package recommended

import (
	"slices"

	"github.com/3nderXP/elo/internal/addon"
)

type List []addon.Key

// Addons starts with what comes first. Each one also has a card on the site, and
// docs/specs/addons.md says who may be here.
var Addons = List{
	"modrinth:36snHc8q", // Potato Edition
}

func (l List) Has(key addon.Key) bool { return slices.Contains(l, key) }
