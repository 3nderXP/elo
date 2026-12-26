package addon

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/manifest"
)

type State string

const (
	Managed  State = "managed"
	Modified State = "modified"
	Missing  State = "missing"
	// External is a file that Elo does not manage.
	External State = "external"
)

// Installed is an addon of an instance. An external one has only a name and a file.
type Installed struct {
	Record
	State State
	// Size and ChangedAt are of the file, and zero when it is missing.
	Size      int64
	ChangedAt time.Time
}

func (i Installed) measured(directory string) Installed {
	if info, err := os.Stat(i.File.in(directory)); err == nil && i.State != Missing {
		i.Size, i.ChangedAt = info.Size(), info.ModTime()
	}
	return i
}

// List returns the managed addons and then the external files.
func (m Manager) List(name instance.Name) ([]Installed, error) {
	registered, err := m.registry(name)
	if err != nil {
		return nil, err
	}
	known := integrityOf(m, name)
	var list []Installed
	for _, record := range registered.records {
		state, err := known.state(record, m.directory(name))
		if err != nil {
			return nil, err
		}
		list = append(list, Installed{Record: record, State: state}.measured(m.directory(name)))
	}
	// Without the saved hashes the next list is only slower.
	_ = known.save()

	external, err := externalFiles(registered, m.directory(name))
	for _, installed := range external {
		list = append(list, installed.described(m.directory(name)).measured(m.directory(name)))
	}
	return list, err
}

// described uses the name that a mod gives itself, if it can be read.
func (i Installed) described(directory string) Installed {
	if i.File.Type != Mod {
		return i
	}
	file, err := os.Open(i.File.in(directory))
	if err != nil {
		return i
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return i
	}
	contents, _ := manifest.ReadAlone(file, info.Size())
	i.Record = externalRecord(i.File, contents)
	return i
}

// Present returns the addons that Elo manages and whose files are in place. Unlike List, it
// does not check their content, so it is fast enough for every instance at once.
func (m Manager) Present(name instance.Name) (map[Key]bool, error) {
	registered, err := m.registry(name)
	if err != nil {
		return nil, err
	}
	present := make(map[Key]bool, len(registered.records))
	for _, record := range registered.records {
		present[record.Key] = record.isPresent(m.directory(name))
	}
	return present, nil
}

func (r Record) isPresent(directory string) bool {
	return r.File.isValid() && exists(r.File.in(directory))
}

func integrityOf(m Manager, name instance.Name) integrity {
	return readIntegrity(m.home.AddonCacheDirectory(string(name)))
}

func (i *integrity) state(record Record, directory string) (State, error) {
	if !record.File.isValid() {
		return Missing, nil
	}
	path := record.File.in(directory)
	regular, err := isRegular(path)
	if err != nil || !regular {
		return Missing, err
	}
	hash, err := i.hash(record.Key, path)
	if err != nil {
		return "", err
	}
	if hash != record.SHA512 {
		return Modified, nil
	}
	return Managed, nil
}

func externalFiles(registered registry, directory string) ([]Installed, error) {
	managed := map[File]bool{}
	for _, record := range registered.records {
		managed[record.File] = true
	}
	var external []Installed
	for _, kind := range installable {
		entries, err := os.ReadDir(filepath.Join(directory, kind.folder()))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		for _, entry := range entries {
			file := File{Type: kind, Name: entry.Name()}
			if entry.Type().IsRegular() && !managed[file] {
				external = append(external, Installed{Record: Record{Name: file.Name, File: file}, State: External})
			}
		}
	}
	return external, nil
}
