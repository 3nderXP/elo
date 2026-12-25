package addon

import (
	"github.com/3nderXP/elo/internal/instance"
)

// Pin keeps an addon at its version, or lets it be updated again.
func (m Manager) Pin(name instance.Name, provider, idOrSlug string, isPinned bool) (Record, error) {
	source, _, err := m.provider(provider)
	if err != nil {
		return Record{}, err
	}
	registered, err := m.registry(name)
	if err != nil {
		return Record{}, err
	}
	record, found := registered.findByName(source, idOrSlug)
	if !found {
		return Record{}, NotInstalledError{Text: string(NewKey(source, idOrSlug))}
	}
	return record, m.PinRecord(name, record.Key, isPinned)
}

// PinRecord is Pin for an addon that is already known.
func (m Manager) PinRecord(name instance.Name, key Key, isPinned bool) error {
	return m.exclusively(func() error {
		registered, err := m.registry(name)
		if err != nil {
			return err
		}
		record, found := registered.find(key)
		if !found {
			return NotInstalledError{Text: string(key)}
		}
		record.IsPinned = isPinned
		if err := registered.put(record); err != nil {
			return err
		}
		return registered.write()
	})
}
