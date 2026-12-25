package addon

import (
	"slices"

	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/instance"
)

// Revision changes addons together with other files, as the update of a modpack does.
type Revision struct {
	history.Change
	Forgotten []Key
	Records   []Record
}

// Revise expects files that are already checked. The caller must have the lock.
func (m Manager) Revise(name instance.Name, revision Revision) error {
	registered, err := m.registry(name)
	if err != nil {
		return err
	}
	change := revision.Change
	for _, record := range revision.Records {
		existing, managed := registered.find(record.Key)
		if managed {
			copied, err := configurationOf(existing, m.directory(name))
			if err != nil {
				return err
			}
			change.Copied = append(change.Copied, copied...)
		}
		if err := registered.put(record); err != nil {
			return err
		}
	}
	// What leaves is kept already.
	change.Copied = slices.DeleteFunc(change.Copied, func(path string) bool { return slices.Contains(change.Removed, path) })
	for _, key := range revision.Forgotten {
		if err := registered.remove(key); err != nil {
			return err
		}
	}
	return m.commit(name, registered, change)
}
