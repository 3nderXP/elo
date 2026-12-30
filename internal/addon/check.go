package addon

import (
	"slices"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/lineup"
)

// FixKind is how a problem can be solved.
type FixKind string

const (
	NoFix FixKind = ""
	// FixByUpdate updates an installed addon.
	FixByUpdate FixKind = "update"
	// FixByInstall downloads a missing addon, or one whose file is missing or damaged.
	FixByInstall FixKind = "install"
	// FixByRemoval removes a file.
	FixByRemoval FixKind = "remove"
	// FixByTurningOn turns on an addon that is off and that another one needs.
	FixByTurningOn FixKind = "turn on"
)

// Fix points to the addon that solves a problem.
type Fix struct {
	Kind FixKind
	Key  Key
	// Name is the identifier of the mod when Elo knows nothing else about it.
	Name string
	File File
}

// Finding is a problem of an instance.
type Finding struct {
	lineup.Problem
	// State is for a file that is missing or was changed.
	State State
	Fix   Fix
}

// IsSerious leaves out a file that the user changed, which is probably on purpose.
func (f Finding) IsSerious() bool { return f.State != Modified }

func CountSerious(findings []Finding) int {
	count := 0
	for _, finding := range findings {
		if finding.IsSerious() {
			count++
		}
	}
	return count
}

// Check finds what may keep the game from opening. It only reads files.
func (m Manager) Check(name instance.Name) ([]Finding, error) {
	state, err := m.inspect(name)
	if err != nil {
		return nil, err
	}
	var findings []Finding
	known := integrityOf(m, name)
	for _, record := range state.registered.records {
		// The game does not open it, so nothing about it is a problem.
		if record.File.IsOff() {
			continue
		}
		situation, err := known.state(record, state.directory)
		if err != nil {
			return nil, err
		}
		if situation == Managed {
			continue
		}
		finding := Finding{Problem: lineup.Problem{Member: lineup.Member{ID: memberID(record), Name: record.Name}}, State: situation}
		if situation == Missing && !record.Key.IsLocal() {
			finding.Fix = fixOf(FixByInstall, record)
		}
		findings = append(findings, finding)
	}
	for _, problem := range state.mods.Problems() {
		findings = append(findings, Finding{Problem: problem, Fix: state.fixFor(problem)})
	}
	return findings, nil
}

func (i inspection) fixFor(problem lineup.Problem) Fix {
	switch problem.Kind {
	case lineup.Missing:
		return i.missingAddon(problem)
	case lineup.Repeated:
		return i.repeatedFile(problem)
	case lineup.WrongVersion:
		return i.updateOfTheOlder(problem)
	case lineup.Incompatible:
		return i.updateOf(problem.Other.ID, problem.Member.ID)
	case lineup.Damaged:
		return i.downloadAgain(problem.Member.ID)
	}
	return i.fittingRelease(problem.Member.ID)
}

// fittingRelease is for a file of another game or loader.
func (i inspection) fittingRelease(id string) Fix {
	if update := i.updateOf(id); update.Kind != NoFix {
		return update
	}
	return i.removalOf(id)
}

// missingAddon prefers what is only off. For the rest, it trusts only what the provider names as a
// dependency, because the name of a mod is not always the name of a project.
func (i inspection) missingAddon(problem lineup.Problem) Fix {
	record, found := i.find(problem.Member.ID)
	if !found {
		return Fix{}
	}
	for _, id := range i.everyone.MainNeeds()[problem.Member.ID] {
		if needed, _ := i.find(id); needed.File.IsOff() {
			return fixOf(FixByTurningOn, needed)
		}
	}
	at := slices.IndexFunc(record.Dependencies, func(key Key) bool {
		needed, managed := i.registered.find(key)
		return !managed || !needed.isPresent(i.directory)
	})
	if at < 0 {
		return Fix{}
	}
	key := record.Dependencies[at]
	if needed, managed := i.registered.find(key); managed {
		return fixOf(FixByInstall, needed)
	}
	return Fix{Kind: FixByInstall, Key: key, Name: problem.Mod}
}

func fixOf(kind FixKind, record Record) Fix {
	return Fix{Kind: kind, Key: record.Key, Name: record.Name, File: record.File}
}

// repeatedFile keeps the file that Elo manages, because it can be updated.
func (i inspection) repeatedFile(problem lineup.Problem) Fix {
	for _, id := range []string{problem.Other.ID, problem.Member.ID} {
		if record, found := i.find(id); found && (record.Key == "" || record.Key.IsLocal()) {
			return fixOf(FixByRemoval, record)
		}
	}
	return i.removalOf(problem.Member.ID)
}

// updateOfTheOlder updates who asks when what it asks for is already too new.
func (i inspection) updateOfTheOlder(problem lineup.Problem) Fix {
	if problem.Accepts.IsBehind(problem.Found) {
		return i.updateOf(problem.Member.ID)
	}
	return i.updateOf(problem.Other.ID)
}

func (i inspection) updateOf(ids ...string) Fix {
	for _, id := range ids {
		record, managed := i.registered.find(Key(id))
		if managed && !record.Key.IsLocal() && !record.IsPinned {
			return fixOf(FixByUpdate, record)
		}
	}
	return Fix{}
}

func (i inspection) downloadAgain(id string) Fix {
	record, managed := i.registered.find(Key(id))
	if !managed || record.Key.IsLocal() {
		return i.removalOf(id)
	}
	return Fix{}
}

func (i inspection) removalOf(id string) Fix {
	record, found := i.find(id)
	if !found {
		return Fix{}
	}
	return fixOf(FixByRemoval, record)
}
