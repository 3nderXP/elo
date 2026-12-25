package addon

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/manifest"
)

// Adoption is a checked list of files that Elo can start to manage without moving them.
type Adoption struct {
	// Records has what will be managed. One without a provider cannot be updated.
	Records []Record
	// Unknown has the files that no provider has.
	Unknown []Record
	// Repeated has the files of addons that are already managed, in another version.
	Repeated []Record
	instance instance.Name
	manager  Manager
}

// PlanAdoption looks for a file at the providers, by its hash. A file that they do not
// have is described by what it says about itself.
func (m Manager) PlanAdoption(ctx context.Context, name instance.Name, file File) (Adoption, error) {
	registered, err := m.registry(name)
	if err != nil {
		return Adoption{}, err
	}
	if err := checkAdoptable(file, registered, m.directory(name)); err != nil {
		return Adoption{}, err
	}
	planned, err := m.identify(ctx, name, registered, []File{file})
	if ctx.Err() != nil {
		return Adoption{}, ctx.Err()
	}
	// Adopting must also work without internet.
	if _, isOffline := errors.AsType[ProviderError](err); err != nil && !isOffline {
		return Adoption{}, err
	}
	_, isManaged := registered.findByFile(file)
	if len(planned.Repeated) > 0 || (isManaged && len(planned.Records) == 0) {
		return Adoption{}, AlreadyManagedError{File: file}
	}
	planned.Records, planned.Unknown = append(planned.Records, planned.Unknown...), nil
	return planned, nil
}

// PlanRecognition looks for every file that no provider was asked about.
func (m Manager) PlanRecognition(ctx context.Context, name instance.Name) (Adoption, error) {
	registered, err := m.registry(name)
	if err != nil {
		return Adoption{}, err
	}
	external, err := externalFiles(registered, m.directory(name))
	if err != nil {
		return Adoption{}, err
	}
	var files []File
	for _, installed := range external {
		files = append(files, installed.File)
	}
	for _, record := range registered.records {
		if record.Key.IsLocal() && record.isPresent(m.directory(name)) {
			files = append(files, record.File)
		}
	}
	return m.identify(ctx, name, registered, files)
}

func (m Manager) identify(ctx context.Context, name instance.Name, registered registry, files []File) (Adoption, error) {
	planned := Adoption{instance: name, manager: m}
	left := map[string]Record{}
	for _, file := range files {
		record, err := m.localRecord(name, registered, file)
		// It is a link to nothing.
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return Adoption{}, err
		}
		left[record.SHA512] = record
	}
	var problem error
	for _, source := range m.providers.Names() {
		provider, err := m.providers.find(source)
		if err != nil {
			return Adoption{}, err
		}
		found, err := identifyFrom(ctx, source, provider, left)
		problem = errors.Join(problem, err)
		for _, record := range found {
			delete(left, record.SHA512)
			if _, managed := registered.find(record.Key); managed || slices.Contains(keysOf(planned.Records), record.Key) {
				planned.Repeated = append(planned.Repeated, record)
				continue
			}
			planned.Records = append(planned.Records, record)
		}
	}
	for _, file := range files {
		for _, record := range left {
			if record.File == file {
				planned.Unknown = append(planned.Unknown, record)
			}
		}
	}
	slices.SortFunc(planned.Records, func(first, second Record) int { return cmp.Compare(first.Name, second.Name) })
	return planned, problem
}

// localRecord describes a file without a provider.
func (m Manager) localRecord(name instance.Name, registered registry, file File) (Record, error) {
	path := file.in(m.directory(name))
	hash, err := hashFile(path)
	if err != nil {
		return Record{}, err
	}
	if record, managed := registered.findByFile(file); managed {
		record.SHA512 = hash
		return record, nil
	}
	var contents manifest.Contents
	if file.Type == Mod {
		contents, _, err = readContents(path)
	}
	record := externalRecord(file, contents)
	record.Key, record.Slug, record.SHA512, record.Origin = LocalKey(file), file.Name, hash, Chosen
	record.ReleaseID = localSource
	if record.ReleaseNumber == "" {
		record.ReleaseNumber = localSource
	}
	record.Relations = Relations{knowsDependencies: true, knowsAll: true}
	return record, err
}

func identifyFrom(ctx context.Context, source string, provider Provider, files map[string]Record) ([]Record, error) {
	hashes := make([]string, 0, len(files))
	for hash := range files {
		hashes = append(hashes, hash)
	}
	slices.Sort(hashes)
	if len(hashes) == 0 {
		return nil, nil
	}
	releases, err := provider.Identify(ctx, hashes)
	if err != nil || len(releases) == 0 {
		return nil, err
	}
	var ids []string
	for _, release := range releases {
		ids = append(ids, release.ProjectID)
	}
	projects, err := projectsByID(ctx, provider, ids)
	if err != nil {
		return nil, err
	}
	var found []Record
	for _, hash := range hashes {
		release, exists := releases[hash]
		project, hasProject := projects[release.ProjectID]
		if !exists || !hasProject || project.Type != files[hash].File.Type {
			continue
		}
		record := newRecord(NewKey(source, project.ID), project, release)
		// The user may have renamed the file.
		record.File, record.SHA512, record.Origin = files[hash].File, hash, files[hash].Origin
		if record.Dependencies, err = dependencyKeys(ctx, source, provider, release); err != nil {
			return nil, err
		}
		found = append(found, record)
	}
	return found, nil
}

func checkAdoptable(file File, registered registry, directory string) error {
	if err := requireRegular(file, directory); err != nil {
		return err
	}
	if record, managed := registered.findByFile(file); managed && !record.Key.IsLocal() {
		return AlreadyManagedError{File: file}
	}
	return nil
}

func (a Adoption) Apply() error {
	return a.manager.exclusively(func() error {
		registered, err := a.manager.registry(a.instance)
		if err != nil {
			return err
		}
		for _, record := range a.Records {
			if err := a.adopt(record, &registered); err != nil {
				return err
			}
		}
		return registered.write()
	})
}

func (a Adoption) adopt(record Record, registered *registry) error {
	directory := a.manager.directory(a.instance)
	if err := checkAdoptable(record.File, *registered, directory); err != nil {
		return err
	}
	if state, err := physicalState(record, directory); err != nil || state != Managed {
		return errors.Join(err, ChangedError{File: record.File})
	}
	if existing, managed := registered.findByFile(record.File); managed {
		if err := registered.remove(existing.Key); err != nil {
			return err
		}
	}
	return registered.put(record)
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
