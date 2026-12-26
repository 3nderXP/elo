package lineup

import (
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/manifest"
)

type Kind string

const (
	// Damaged is a file that cannot be read.
	Damaged Kind = "damaged"
	// WrongLoader is a mod for another loader.
	WrongLoader Kind = "wrong loader"
	// WrongGame is a mod for another version of Minecraft.
	WrongGame Kind = "wrong game"
	// Missing is a mod that nothing brings.
	Missing Kind = "missing"
	// WrongVersion is a mod that is there, but not in a version that serves.
	WrongVersion Kind = "wrong version"
	Incompatible Kind = "incompatible"
	// Repeated is a mod that two files bring.
	Repeated Kind = "repeated"
)

// Problem is something that may keep the game from opening.
type Problem struct {
	Kind Kind
	// Member is who has the problem.
	Member Member
	// Other is the member that causes it, when there is one.
	Other Member
	// Mod is the identifier of the mod that is missing, wrong, or repeated.
	Mod     string
	Accepts manifest.Range
	// Found is the version that is there.
	Found string
}

// IsAbout tells whether two problems are of the same member with the same mod, even when
// they are not equal.
func (p Problem) IsAbout(other Problem) bool {
	return p.Member.ID == other.Member.ID && p.Mod == other.Mod
}

func (p Problem) isSame(other Problem) bool {
	return p.Kind == other.Kind && p.Member.ID == other.Member.ID && p.Other.ID == other.Other.ID && p.Mod == other.Mod
}

// Problems returns nothing about the mods of a game whose loader is not known.
func (l Lineup) Problems() []Problem {
	offers := l.offers()
	problems := l.repeated()
	for i := range l.members {
		problems = append(problems, l.problemsOf(&l.members[i], offers)...)
	}
	return problems
}

// NewIn returns the problems that another lineup has and this one does not.
func (l Lineup) NewIn(changed Lineup) []Problem {
	known := l.Problems()
	return slices.DeleteFunc(changed.Problems(), func(problem Problem) bool {
		return slices.ContainsFunc(known, problem.isSame)
	})
}

// Misplaced returns the identifiers of the members for another game or loader.
func (l Lineup) Misplaced() []string {
	var ids []string
	for _, problem := range l.Problems() {
		if problem.Kind == WrongGame || problem.Kind == WrongLoader {
			ids = append(ids, problem.Member.ID)
		}
	}
	return ids
}

func (l Lineup) problemsOf(member *reading, offers map[string][]offer) []Problem {
	if member.IsDamaged {
		return []Problem{{Kind: Damaged, Member: member.Member}}
	}
	if l.isForAnotherLoader(member, offers) {
		return []Problem{{Kind: WrongLoader, Member: member.Member}}
	}
	var problems []Problem
	for _, relation := range member.relations() {
		if problem, exists := l.judge(member, relation, offers); exists {
			problems = append(problems, problem)
		}
	}
	return problems
}

// connectors are mods that let NeoForge and Forge open the mods of Fabric.
var connectors = []string{"connector", "connectormod"}

func (l Lineup) isForAnotherLoader(member *reading, offers map[string][]offer) bool {
	loaders := member.Contents.Loaders()
	if !slices.Contains([]string{manifest.Fabric, manifest.Quilt, manifest.Forge, manifest.NeoForge}, l.game.Loader) || len(loaders) == 0 {
		return false
	}
	accepted := l.acceptedLoaders()
	if slices.ContainsFunc(connectors, func(id string) bool { return len(offers[id]) > 0 }) {
		accepted = append(accepted, manifest.Fabric)
	}
	return !slices.ContainsFunc(loaders, func(loader string) bool { return slices.Contains(accepted, loader) })
}

func (l Lineup) acceptedLoaders() []string {
	switch l.game.Loader {
	case manifest.Quilt:
		return []string{manifest.Quilt, manifest.Fabric}
	case manifest.NeoForge:
		return []string{manifest.NeoForge, manifest.Forge}
	}
	return []string{l.game.Loader}
}

const minecraft = "minecraft"

// platform has what comes with the game or its loader. Elo does not know which versions
// the launcher has.
var platform = []string{
	minecraft, "java", "fabricloader", "fabric-loader", "quilt_loader", "forge", "neoforge", "fml", "mixinextras", "mixin",
	"javafml", "lowcodefml",
}

func (l Lineup) judge(member *reading, relation manifest.Relation, offers map[string][]offer) (Problem, bool) {
	problem := Problem{Member: member.Member, Mod: relation.ID, Accepts: relation.Accepts}
	if relation.ID == minecraft {
		problem.Kind, problem.Found = WrongGame, l.game.Version
		return problem, relation.Kind != manifest.Incompatible && l.isAnotherGame(relation.Accepts)
	}
	if slices.Contains(platform, relation.ID) {
		return Problem{}, false
	}
	// A mod may bring what it needs, or name itself.
	others := offers[relation.ID]
	if relation.Kind == manifest.Incompatible {
		return problem.withIncompatible(others)
	}
	if len(others) == 0 {
		problem.Kind = Missing
		return problem, relation.Kind == manifest.Required
	}
	return problem.withWrongVersion(others)
}

// alsoServed has the older versions that Forge and NeoForge also accept, from the
// VersionSupportMatrix of their loaders.
var alsoServed = map[string][]string{
	"1.16.4": {"1.16.3"},
	"1.16.5": {"1.16.3", "1.16.4"},
	"1.19.2": {"1.19.1"},
	"1.21.1": {"1.21"},
}

// isAnotherGame ignores snapshots, which each loader names in its own way.
func (l Lineup) isAnotherGame(accepts manifest.Range) bool {
	isRelease := l.game.Version != "" && strings.Trim(l.game.Version, "0123456789.") == ""
	served := []string{l.game.Version}
	if l.game.Loader == manifest.Forge || l.game.Loader == manifest.NeoForge {
		served = append(served, alsoServed[l.game.Version]...)
	}
	return isRelease && !slices.ContainsFunc(served, func(version string) bool { return accepts.Accepts(version) != manifest.No })
}

func (p Problem) withIncompatible(others []offer) (Problem, bool) {
	for _, other := range others {
		if other.member.ID != p.Member.ID && other.isServing(p.Accepts) == manifest.Yes {
			p.Kind, p.Other, p.Found = Incompatible, other.member.Member, other.version
			return p, true
		}
	}
	return Problem{}, false
}

// withWrongVersion needs only one of the files to have a version that serves, because the
// loader chooses it.
func (p Problem) withWrongVersion(others []offer) (Problem, bool) {
	for _, other := range others {
		if other.isServing(p.Accepts) != manifest.No {
			return Problem{}, false
		}
	}
	p.Kind, p.Other, p.Found = WrongVersion, others[0].member.Member, others[0].version
	return p, true
}

func (l Lineup) repeated() []Problem {
	first := map[string]Member{}
	var problems []Problem
	for _, member := range l.members {
		for _, mod := range member.manifest.Mods {
			if mod.ID == "" {
				continue
			}
			if other, isRepeated := first[mod.ID]; isRepeated && other.ID != member.ID {
				problems = append(problems, Problem{Kind: Repeated, Member: member.Member, Other: other, Mod: mod.ID, Found: mod.Version})
				continue
			}
			first[mod.ID] = member.Member
		}
	}
	return problems
}
