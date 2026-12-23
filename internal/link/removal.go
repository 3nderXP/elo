package link

import (
	"errors"
	"slices"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
)

// Removal is a checked removal that waits for the user's confirmation.
type Removal struct {
	manager Manager
	name    instance.Name
}

func (m Manager) PlanRemoval(name instance.Name) (Removal, error) {
	return Removal{manager: m, name: name}, m.checkUnused(name)
}

func (r Removal) Apply() error {
	return r.manager.exclusively(func() error {
		// It may have been activated while the user decided.
		if err := r.manager.checkUnused(r.name); err != nil {
			return err
		}
		return r.manager.library.Remove(r.name)
	})
}

func (m Manager) checkUnused(name instance.Name) error {
	chosen, err := settings.Load(m.home)
	if err != nil {
		return err
	}
	if !m.library.Contains(name) {
		return instance.NotFoundError{Name: name}
	}
	records, err := readRecords(m.home, "")
	if err != nil {
		return err
	}
	inUse := append(records.instances(), chosen.ActiveInstance())
	if slices.ContainsFunc(inUse, func(used string) bool { return m.library.AreSame(name, instance.Name(used)) }) {
		return instance.ActiveError{Name: name}
	}
	return m.checkUnlinked(name)
}

// checkUnlinked finds links that the records do not have.
func (m Manager) checkUnlinked(name instance.Name) error {
	current, err := m.current()
	if _, missing := errors.AsType[settings.DirectoryNotFoundError](err); missing {
		return nil
	}
	if err != nil {
		return err
	}
	selected, err := current.selectFor(name)
	if err != nil {
		return err
	}
	for _, path := range selected.paths {
		at, err := current.workspace.inspect(path)
		if err != nil {
			return err
		}
		if at.occupant == ownLink && m.library.AreSame(name, at.instance) {
			return instance.ActiveError{Name: name}
		}
	}
	return nil
}
