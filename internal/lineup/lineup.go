// Package lineup tells whether the mods of an instance work together, by what they say about
// themselves.
package lineup

import (
	"cmp"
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
	// isGuessed means that the mods are the ones of the previous version of the file.
	isGuessed bool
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

// WithUnread replaces a member by a version that could not be read. It is expected to bring
// the same mods, in versions that nobody knows.
func (l Lineup) WithUnread(member Member) Lineup {
	changed := l.With(member)
	at := slices.IndexFunc(l.members, func(existing reading) bool { return existing.ID == member.ID })
	if at < 0 {
		return changed
	}
	guessed := &changed.members[len(changed.members)-1]
	guessed.isGuessed = true
	guessed.manifest = manifest.Manifest{Mods: withoutRelations(l.members[at].manifest.Mods), Carried: l.members[at].manifest.Carried}
	return changed
}

func withoutRelations(mods []manifest.Mod) []manifest.Mod {
	alone := slices.Clone(mods)
	for i := range alone {
		alone[i].Relations = nil
	}
	return alone
}

// For returns the same members in another game.
func (l Lineup) For(game Game) Lineup {
	members := make([]Member, len(l.members))
	for i, existing := range l.members {
		members[i] = existing.Member
	}
	return New(game, members)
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
	// isCarried means that the mod is inside the file of another one.
	isCarried bool
}

func (o offer) isServing(accepts manifest.Range) manifest.Answer {
	if o.member.isGuessed && !accepts.IsAny() {
		return manifest.Unknown
	}
	return accepts.Accepts(o.version)
}

// offers has who brings each mod.
func (l Lineup) offers() map[string][]offer {
	offers := map[string][]offer{}
	for i := range l.members {
		member := &l.members[i]
		for i, mod := range slices.Concat(member.manifest.Mods, member.manifest.Carried) {
			for _, id := range append([]string{mod.ID}, mod.Aliases...) {
				offers[id] = append(offers[id], offer{member: member, version: mod.Version, isCarried: i >= len(member.manifest.Mods)})
			}
		}
	}
	return offers
}

// Needs returns, for each member, the others that bring what it requires.
func (l Lineup) Needs() map[string][]string {
	everyone := func(_ string, offered []offer) []offer { return offered }
	return l.needsFrom(everyone)
}

// MainNeeds returns only the others that a person would install for a member. Many mods carry
// parts of a library, so Needs also has mods that have nothing to do with it.
func (l Lineup) MainNeeds() map[string][]string {
	asked := l.askedByName()
	return l.needsFrom(func(member string, offered []offer) []offer { return mainOffers(member, offered, asked) })
}

// askedByName counts how many members require something that another one is, and not only
// carries.
func (l Lineup) askedByName() map[string]int {
	asked := map[string]int{}
	for _, users := range l.needsFrom(func(_ string, offered []offer) []offer {
		return slices.DeleteFunc(slices.Clone(offered), offer.carries)
	}) {
		for _, used := range users {
			asked[used]++
		}
	}
	return asked
}

func (o offer) carries() bool { return o.isCarried }

func mainOffers(member string, offered []offer, asked map[string]int) []offer {
	bringsItself := func(one offer) bool { return one.member.ID == member }
	if slices.ContainsFunc(offered, bringsItself) {
		return nil
	}
	main := slices.DeleteFunc(slices.Clone(offered), offer.carries)
	if len(main) > 0 || len(offered) == 0 {
		return main
	}
	// The library is the one that others ask for. The rest only have some of its parts.
	return []offer{slices.MaxFunc(offered, func(first, second offer) int { return cmp.Compare(asked[first.member.ID], asked[second.member.ID]) })}
}

func (l Lineup) needsFrom(choose func(member string, offered []offer) []offer) map[string][]string {
	offers, needs := l.offers(), map[string][]string{}
	for _, member := range l.members {
		for _, relation := range member.relations() {
			if relation.Kind != manifest.Required {
				continue
			}
			for _, offered := range choose(member.ID, offers[relation.ID]) {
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
