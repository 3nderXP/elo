package addon

import (
	"context"
	"slices"

	"golang.org/x/sync/errgroup"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/lineup"
)

// FixKind is how a problem can be solved without losing the addon. Turning it off or removing it is
// always possible too.
type FixKind string

const (
	NoFix FixKind = ""
	// FixByUpdate updates an installed addon.
	FixByUpdate FixKind = "update"
	// FixByInstall downloads a missing addon, or one whose file is missing or damaged.
	FixByInstall FixKind = "install"
	// FixByTurningOn turns on an addon that is off and that another one needs.
	FixByTurningOn FixKind = "turn on"
	// AlreadyNewest is an update that does not exist.
	AlreadyNewest FixKind = "newest"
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
	// Culprit is what to turn off or remove to end the problem: who has it, or the file to give up
	// when two have the same mod.
	Culprit Record
}

// CanTurnOff is false for a file that is gone.
func (f Finding) CanTurnOff() bool { return f.State != Missing }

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

// Check finds what may keep the game from opening. It only reads files, so it does not know whether
// an update exists.
func (m Manager) Check(name instance.Name) ([]Finding, error) {
	state, err := m.inspect(name)
	if err != nil {
		return nil, err
	}
	return m.findingsIn(name, state)
}

// CheckUpdates is Check, and asks the providers whether the updates that it suggests exist. Without
// an answer, they are still suggested.
func (m Manager) CheckUpdates(ctx context.Context, name instance.Name) ([]Finding, error) {
	state, err := m.inspect(name)
	if err != nil {
		return nil, err
	}
	state.newest = map[Key]bool{}
	for {
		findings, err := m.findingsIn(name, state)
		unknown := updatesNotIn(state.newest, findings)
		if err != nil || len(unknown) == 0 {
			return findings, err
		}
		if m.findNewest(ctx, name, unknown, state.newest) != nil {
			return findings, nil
		}
	}
}

func updatesNotIn(known map[Key]bool, findings []Finding) []Key {
	var keys []Key
	for _, finding := range findings {
		key := finding.Fix.Key
		if _, isKnown := known[key]; finding.Fix.Kind == FixByUpdate && !isKnown && !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys
}

// findNewest writes down which addons have nothing newer for the instance.
func (m Manager) findNewest(ctx context.Context, name instance.Name, keys []Key, newest map[Key]bool) error {
	planner, _, err := m.newPlanner(name, "")
	if err != nil {
		return err
	}
	isNewest := make([]bool, len(keys))
	group, running := errgroup.WithContext(ctx)
	group.SetLimit(simultaneousRequests)
	for i, key := range keys {
		record, _ := planner.registered.find(key)
		group.Go(func() error {
			_, releases, err := planner.newer(running, record)
			isNewest[i] = len(releases) == 0
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return err
	}
	for i, key := range keys {
		newest[key] = isNewest[i]
	}
	return nil
}

func (m Manager) findingsIn(name instance.Name, state inspection) ([]Finding, error) {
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
		member := lineup.Member{ID: memberID(record), Name: record.Name}
		finding := Finding{Problem: lineup.Problem{Member: member}, State: situation, Culprit: record}
		if situation == Missing && !record.Key.IsLocal() {
			finding.Fix = fixOf(FixByInstall, record)
		}
		findings = append(findings, finding)
	}
	for _, problem := range state.mods.Problems() {
		findings = append(findings, Finding{Problem: problem, Fix: state.fixFor(problem), Culprit: state.culpritOf(problem)})
	}
	return findings, nil
}

func (i inspection) fixFor(problem lineup.Problem) Fix {
	switch problem.Kind {
	case lineup.Missing:
		return i.missingAddon(problem)
	case lineup.WrongVersion:
		return i.updateOfTheOlder(problem)
	case lineup.Incompatible:
		return i.updateOf(problem.Other.ID, problem.Member.ID)
	case lineup.WrongGame, lineup.WrongLoader:
		return i.updateOf(problem.Member.ID)
	}
	return Fix{}
}

// culpritOf gives up the file that Elo does not manage when two have the same mod, because the other
// can be updated.
func (i inspection) culpritOf(problem lineup.Problem) Record {
	culprit, _ := i.find(problem.Member.ID)
	other, found := i.find(problem.Other.ID)
	if problem.Kind == lineup.Repeated && found && !other.isFromProvider() {
		return other
	}
	return culprit
}

func (r Record) isFromProvider() bool { return r.Key != "" && !r.Key.IsLocal() }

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

// updateOfTheOlder updates who asks when what it asks for is already too new.
func (i inspection) updateOfTheOlder(problem lineup.Problem) Fix {
	if problem.Accepts.IsBehind(problem.Found) {
		return i.updateOf(problem.Member.ID)
	}
	return i.updateOf(problem.Other.ID)
}

// updateOf prefers the first one, unless nothing newer exists.
func (i inspection) updateOf(ids ...string) Fix {
	var none Fix
	for _, id := range ids {
		record, managed := i.registered.find(Key(id))
		if !managed || !record.isFromProvider() || record.IsPinned {
			continue
		}
		if !i.newest[record.Key] {
			return fixOf(FixByUpdate, record)
		}
		if none.Kind == NoFix {
			none = fixOf(AlreadyNewest, record)
		}
	}
	return none
}
