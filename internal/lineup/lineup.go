// Package lineup tells whether the mods of an instance work together, by what they say about
// themselves.
package lineup

import (
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/manifest"
)

// Game is what the mods run on. An empty field is not known.
type Game struct {
	Version string
	Loader  string
}

// Member is one mod file.
type Member struct {
	// ID does not change when the file is updated.
	ID        string
	Name      string
	Contents  manifest.Contents
	IsDamaged bool
}

// Lineup is a set of mod files that load together.
type Lineup struct {
	game    Game
	members []reading
}

// reading is a member with what it says to the loader of the game.
type reading struct {
	Member
	manifest manifest.Manifest
	isKnown  bool
}

func New(game Game, members []Member) Lineup {
	lineup := Lineup{game: game}
	for _, member := range members {
		lineup.members = append(lineup.members, lineup.read(member))
	}
	return lineup
}

func (l Lineup) read(member Member) reading {
	description, isKnown := member.Contents.For(l.game.Loader)
	return reading{Member: member, manifest: description, isKnown: isKnown}
}

// With returns the lineup after a member is added, or replaced by another version.
func (l Lineup) With(member Member) Lineup {
	changed := l.Without(member.ID)
	changed.members = append(changed.members, l.read(member))
	return changed
}

func (l Lineup) Without(id string) Lineup {
	l.members = slices.DeleteFunc(slices.Clone(l.members), func(existing reading) bool { return existing.ID == id })
	return l
}

// Knows tells whether the requirements of a member are known.
func (l Lineup) Knows(id string) bool {
	return slices.ContainsFunc(l.members, func(member reading) bool { return member.ID == id && member.isKnown })
}

// offer is a mod that a member brings.
type offer struct {
	member  *reading
	version string
}

// offers has who brings each mod.
func (l Lineup) offers() map[string][]offer {
	offers := map[string][]offer{}
	for i := range l.members {
		member := &l.members[i]
		for _, mod := range slices.Concat(member.manifest.Mods, member.manifest.Carried) {
			for _, id := range append([]string{mod.ID}, mod.Aliases...) {
				offers[id] = append(offers[id], offer{member: member, version: mod.Version})
			}
		}
	}
	return offers
}

// Needs returns, for each member, the others that bring what it requires.
func (l Lineup) Needs() map[string][]string {
	offers := l.offers()
	needs := map[string][]string{}
	for _, member := range l.members {
		for _, relation := range member.relations() {
			if relation.Kind != manifest.Required {
				continue
			}
			for _, offered := range offers[relation.ID] {
				if offered.member.ID != member.ID {
					needs[member.ID] = append(needs[member.ID], offered.member.ID)
				}
			}
		}
		slices.Sort(needs[member.ID])
		needs[member.ID] = slices.Compact(needs[member.ID])
	}
	return needs
}

func (r reading) relations() []manifest.Relation {
	var relations []manifest.Relation
	for _, mod := range r.manifest.Mods {
		relations = append(relations, mod.Relations...)
	}
	slices.SortStableFunc(relations, func(first, second manifest.Relation) int { return strings.Compare(first.ID, second.ID) })
	return relations
}
