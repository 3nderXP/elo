package addon

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/3nderXP/elo/internal/instance"
)

// Adoption is a checked adoption that waits for the user's confirmation.
type Adoption struct {
	File     File
	instance instance.Name
	manager  Manager
}

// PlanAdoption checks a file that Elo can start to manage without moving it.
func (m Manager) PlanAdoption(name instance.Name, file File) (Adoption, error) {
	registered, err := m.registry(name)
	if err != nil {
		return Adoption{}, err
	}
	planned := Adoption{File: file, instance: name, manager: m}
	return planned, planned.check(registered)
}

func (a Adoption) check(registered registry) error {
	if err := requireRegular(a.File, a.manager.directory(a.instance)); err != nil {
		return err
	}
	if _, managed := registered.findByFile(a.File); managed {
		return AlreadyManagedError{File: a.File}
	}
	return nil
}

func (a Adoption) Apply() error {
	return a.manager.exclusively(func() error {
		registered, err := a.manager.registry(a.instance)
		if err != nil {
			return err
		}
		if err := a.check(registered); err != nil {
			return err
		}
		hash, err := hashFile(a.File.in(a.manager.directory(a.instance)))
		if err != nil {
			return err
		}
		if err := registered.put(a.record(hash)); err != nil {
			return err
		}
		return registered.write()
	})
}

func (a Adoption) record(hash string) Record {
	return Record{
		Key:               LocalKey(a.File),
		Slug:              a.File.Name,
		Name:              a.File.Name,
		ReleaseID:         localSource,
		ReleaseNumber:     localSource,
		File:              a.File,
		SHA512:            hash,
		knowsDependencies: true,
	}
}

// requireRegular also requires the exact name. On disks that ignore letter case, another
// spelling would open a file without finding its record.
func requireRegular(file File, directory string) error {
	entries, err := os.ReadDir(filepath.Dir(file.in(directory)))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if !slices.ContainsFunc(entries, func(entry fs.DirEntry) bool {
		return entry.Name() == file.Name && entry.Type().IsRegular()
	}) {
		return NotRegularError{File: file}
	}
	return nil
}

// LocalKey identifies a file that does not come from a provider.
func LocalKey(file File) Key {
	return NewKey(localSource, hashText(file.String()))
}
