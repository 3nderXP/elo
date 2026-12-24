package addon

import (
	"os"
	"reflect"

	"github.com/3nderXP/elo/internal/instance"
)

// Removal is a checked removal that waits for the user's confirmation.
type Removal struct {
	// Record has only a file when Elo does not manage it.
	Record Record
	// Dependents may stop working without the addon.
	Dependents []Record
	// acceptsChanges is true when the user pointed to the file itself.
	acceptsChanges bool
	instance       instance.Name
	manager        Manager
}

// PlanRemoval refuses a file that the user modified. One that is already gone only
// leaves the registry.
func (m Manager) PlanRemoval(name instance.Name, provider, idOrSlug string) (Removal, error) {
	registered, err := m.registry(name)
	if err != nil {
		return Removal{}, err
	}
	source, _, err := m.provider(provider)
	if err != nil {
		return Removal{}, err
	}
	record, found := registered.findByName(source, idOrSlug)
	if !found {
		return Removal{}, NotInstalledError{Text: string(NewKey(source, idOrSlug))}
	}
	return m.planRemoval(name, registered, record, false)
}

// PlanRecordRemoval is PlanRemoval for an addon that is already known.
func (m Manager) PlanRecordRemoval(name instance.Name, key Key) (Removal, error) {
	registered, err := m.registry(name)
	if err != nil {
		return Removal{}, err
	}
	record, found := registered.find(key)
	if !found {
		return Removal{}, NotInstalledError{Text: string(key)}
	}
	return m.planRemoval(name, registered, record, false)
}

// PlanFileRemoval accepts a file with any content, managed or not.
func (m Manager) PlanFileRemoval(name instance.Name, file File) (Removal, error) {
	registered, err := m.registry(name)
	if err != nil {
		return Removal{}, err
	}
	record, managed := registered.findByFile(file)
	if !managed {
		record = Record{Name: file.Name, File: file}
	}
	return m.planRemoval(name, registered, record, true)
}

func (m Manager) planRemoval(name instance.Name, registered registry, record Record, acceptsChanges bool) (Removal, error) {
	planned := Removal{
		Record:         record,
		acceptsChanges: acceptsChanges,
		instance:       name,
		manager:        m,
	}
	if record.Key != "" {
		planned.Dependents = registered.dependents(record.Key)
	}
	return planned, planned.check()
}

func (r Removal) check() error {
	directory := r.manager.directory(r.instance)
	if r.acceptsChanges {
		return requireRegular(r.Record.File, directory)
	}
	return checkRemovable(r.Record, directory)
}

// checkRemovable accepts only a file that Elo can get again, or one that is gone.
func checkRemovable(record Record, directory string) error {
	if !record.File.isValid() {
		return InvalidRegistryError{Key: record.Key}
	}
	path := record.File.in(directory)
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		return nil
	}
	if err := requireRegular(record.File, directory); err != nil {
		return err
	}
	hash, err := hashFile(path)
	if err != nil {
		return err
	}
	if hash != record.SHA512 {
		return ModifiedError{File: record.File}
	}
	return nil
}

func (r Removal) Apply() error {
	return r.manager.exclusively(func() error {
		registered, err := r.manager.registry(r.instance)
		if err != nil {
			return err
		}
		current, err := r.manager.planRemoval(r.instance, registered, r.currentRecord(registered), r.acceptsChanges)
		if err != nil {
			return err
		}
		// The user accepted to break only the addons of the question.
		if !reflect.DeepEqual(current.Record, r.Record) || !reflect.DeepEqual(keysOf(current.Dependents), keysOf(r.Dependents)) {
			return ChangedError{File: r.Record.File}
		}
		return removeFile(&registered, r.Record, r.manager.directory(r.instance))
	})
}

func (r Removal) currentRecord(registered registry) Record {
	if record, found := registered.findByFile(r.Record.File); found {
		return record
	}
	return Record{Name: r.Record.File.Name, File: r.Record.File}
}

// removeFile deletes the file first. If it is interrupted, the addon is listed as
// missing and can be removed again.
func removeFile(registered *registry, record Record, directory string) error {
	if err := os.Remove(record.File.in(directory)); err != nil && !os.IsNotExist(err) {
		return err
	}
	if record.Key == "" {
		return nil
	}
	if err := registered.remove(record.Key); err != nil {
		return err
	}
	return registered.write()
}
