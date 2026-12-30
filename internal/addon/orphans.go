package addon

import (
	"slices"

	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/lineup"
)

// Cleanup is a checked removal of addons that nothing needs anymore.
type Cleanup struct {
	Orphans []Record
	// Kept tells why other orphans stay, and with them everything that they need.
	Kept     []error
	instance instance.Name
	manager  Manager
}

func (m Manager) PlanCleanup(name instance.Name) (Cleanup, error) {
	state, err := m.inspect(name)
	if err != nil {
		return Cleanup{}, err
	}
	planned := Cleanup{instance: name, manager: m}
	planned.Orphans, planned.Kept = state.removableOrphans(state.registered)
	return planned, nil
}

// inspection is everything that is in an instance, read once.
type inspection struct {
	registered registry
	directory  string
	mods       lineup.Lineup
	// everyone also has the mods that are off, because what they need must stay for them.
	everyone lineup.Lineup
	external []Record
	// newest has the addons that a provider was asked about, and whether nothing newer exists.
	newest map[Key]bool
}

func (m Manager) inspect(name instance.Name) (inspection, error) {
	registered, err := m.registry(name)
	if err != nil {
		return inspection{}, err
	}
	target, err := m.library.Find(name)
	if err != nil {
		return inspection{}, err
	}
	found, err := m.rosterOf(target, registered)
	return inspection{
		registered: registered, directory: m.directory(name),
		mods: found.playing, everyone: found.everyone, external: found.external,
	}, err
}

// removableOrphans starts again whenever it finds one that must stay, because what that
// one needs must stay too.
func (i inspection) removableOrphans(registered registry) (removable []Record, kept []error) {
	needed := needsIn(registered, i.everyone)
	staying := map[Key]bool{}
	for {
		removable = needed.orphans(i.external, staying)
		found := false
		for _, orphan := range removable {
			if problem := checkRemovable(orphan, i.directory); problem != nil {
				staying[orphan.Key], found = true, true
				kept = append(kept, problem)
			}
		}
		if !found {
			return removable, kept
		}
	}
}

// Apply removes only what the user accepted and is still an orphan.
func (c Cleanup) Apply() (removed int, err error) {
	err = c.manager.exclusively(func() error {
		state, err := c.manager.inspect(c.instance)
		if err != nil {
			return err
		}
		orphans, _ := state.removableOrphans(state.registered)
		orphans = slices.DeleteFunc(orphans, func(orphan Record) bool {
			return !slices.Contains(keysOf(c.Orphans), orphan.Key)
		})
		removed = len(orphans)
		return c.manager.takeOut(c.instance, state.registered, orphans)
	})
	return removed, err
}

// takeOut removes files and records together, so that the user can undo it.
func (m Manager) takeOut(name instance.Name, registered registry, records []Record) error {
	change := history.Change{Summary: history.Summary{Action: history.Remove}}
	for _, record := range records {
		change.Subjects = append(change.Subjects, record.Name)
		if record.isPresent(m.directory(name)) {
			change.Removed = append(change.Removed, record.File.String())
		}
		if record.Key == "" {
			continue
		}
		if err := registered.remove(record.Key); err != nil {
			return err
		}
	}
	return m.commit(name, registered, change)
}
