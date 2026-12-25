package addon

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/storage"
)

const (
	registryFile = "addons.conf"

	keyAddons = "addon_ids"

	suffixSlug          = "_slug"
	suffixName          = "_name"
	suffixReleaseID     = "_version_id"
	suffixReleaseNumber = "_version_number"
	suffixFileName      = "_filename"
	suffixSHA512        = "_sha512"
	suffixType          = "_type"
	suffixIsDependency  = "_is_dependency"
	suffixDependencies  = "_dependencies"
)

// Record is what Elo knows about a file that it manages.
type Record struct {
	Key           Key
	Slug          string
	Name          string
	ReleaseID     string
	ReleaseNumber string
	File          File
	SHA512        string
	// IsDependency is false for what the user asked for.
	IsDependency bool
	Dependencies []Key
	// knowsDependencies is false in files of modpacks, whose dependencies were never
	// recorded.
	knowsDependencies bool
}

// registry is the list of managed addons of an instance.
type registry struct {
	path     string
	document storage.Document
	records  []Record
}

func readRegistry(path string) (registry, error) {
	document, err := storage.ReadDocument(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return registry{}, err
	}
	values := document.Values()
	read := registry{path: path, document: document}
	for _, key := range splitKeys(values[keyAddons]) {
		read.records = append(read.records, recordFrom(values, key))
	}
	return read, nil
}

func recordFrom(values map[string]string, key Key) Record {
	value := func(suffix string) string { return values[string(key)+suffix] }
	dependencies, known := values[string(key)+suffixDependencies]
	return Record{
		Key:               key,
		Slug:              value(suffixSlug),
		Name:              value(suffixName),
		ReleaseID:         value(suffixReleaseID),
		ReleaseNumber:     value(suffixReleaseNumber),
		File:              File{Type: Type(value(suffixType)), Name: value(suffixFileName)},
		SHA512:            value(suffixSHA512),
		IsDependency:      value(suffixIsDependency) == "true",
		Dependencies:      splitKeys(dependencies),
		knowsDependencies: known,
	}
}

func splitKeys(text string) []Key {
	var keys []Key
	for key := range strings.SplitSeq(text, ",") {
		if key != "" {
			keys = append(keys, Key(key))
		}
	}
	return keys
}

func keysOf(records []Record) []Key {
	keys := make([]Key, len(records))
	for i, record := range records {
		keys[i] = record.Key
	}
	return keys
}

func joinKeys(keys []Key) string {
	texts := make([]string, len(keys))
	for i, key := range keys {
		texts[i] = string(key)
	}
	return strings.Join(texts, ",")
}

func (r registry) find(key Key) (Record, bool) {
	return r.first(func(record Record) bool { return record.Key == key })
}

func (r registry) findByFile(file File) (Record, bool) {
	return r.first(func(record Record) bool { return record.File == file })
}

func (r registry) findByName(provider, idOrSlug string) (Record, bool) {
	return r.first(func(record Record) bool {
		return record.Key == NewKey(provider, idOrSlug) || record.Slug == idOrSlug
	})
}

func (r registry) first(matches func(Record) bool) (Record, bool) {
	at := slices.IndexFunc(r.records, matches)
	if at < 0 {
		return Record{}, false
	}
	return r.records[at], true
}

// put adds a record, or replaces the one with the same key.
func (r *registry) put(record Record) error {
	at := slices.IndexFunc(r.records, func(existing Record) bool { return existing.Key == record.Key })
	if at < 0 {
		at = len(r.records)
		r.records = append(r.records, Record{})
	}
	r.records[at] = record
	set := func(suffix, value string) error { return r.document.Set(string(record.Key)+suffix, value) }
	err := errors.Join(
		r.setKeys(),
		set(suffixSlug, record.Slug),
		set(suffixName, record.Name),
		set(suffixReleaseID, record.ReleaseID),
		set(suffixReleaseNumber, record.ReleaseNumber),
		set(suffixFileName, record.File.Name),
		set(suffixSHA512, record.SHA512),
		set(suffixType, string(record.File.Type)),
		set(suffixIsDependency, strconv.FormatBool(record.IsDependency)),
	)
	if record.knowsDependencies {
		err = errors.Join(err, set(suffixDependencies, joinKeys(record.Dependencies)))
	}
	return err
}

func (r *registry) remove(key Key) error {
	r.records = slices.DeleteFunc(r.records, func(record Record) bool { return record.Key == key })
	for _, suffix := range []string{
		suffixSlug, suffixName, suffixReleaseID, suffixReleaseNumber, suffixFileName,
		suffixSHA512, suffixType, suffixIsDependency, suffixDependencies,
	} {
		r.document.Unset(string(key) + suffix)
	}
	return r.setKeys()
}

func (r *registry) setKeys() error {
	return r.document.Set(keyAddons, joinKeys(keysOf(r.records)))
}

func (r registry) write() error {
	return r.document.Write(r.path)
}

// dependents returns the addons that need another one.
func (r registry) dependents(key Key) []Record {
	var dependents []Record
	for _, record := range r.records {
		if record.Key != key && slices.Contains(record.Dependencies, key) {
			dependents = append(dependents, record)
		}
	}
	return dependents
}

// orphans returns the dependencies that nothing needs anymore: neither what the user
// asked for, nor the addons that stay for another reason.
func (r registry) orphans(staying map[Key]bool) []Record {
	needed := map[Key]bool{}
	var need func(record Record)
	need = func(record Record) {
		if needed[record.Key] {
			return
		}
		needed[record.Key] = true
		for _, key := range record.Dependencies {
			if dependency, found := r.find(key); found {
				need(dependency)
			}
		}
	}
	for _, record := range r.records {
		if !record.IsDependency || staying[record.Key] {
			need(record)
		}
	}
	return slices.DeleteFunc(slices.Clone(r.records), func(record Record) bool { return needed[record.Key] })
}

// Register adds the files of a modpack to the registry in a directory. The caller must
// have the lock.
func Register(directory string, records []Record) error {
	registered, err := readRegistry(filepath.Join(directory, registryFile))
	if err != nil {
		return err
	}
	for _, record := range records {
		if err := registered.put(record); err != nil {
			return err
		}
	}
	return registered.write()
}

// CheckUnmanaged refuses addons that the instance already has, perhaps in another
// version, because the game does not accept the same mod twice.
func (m Manager) CheckUnmanaged(name instance.Name, records []Record) error {
	registered, err := m.registry(name)
	if err != nil {
		return err
	}
	for _, record := range records {
		if existing, found := registered.find(record.Key); found {
			return AlreadyManagedError{File: existing.File}
		}
	}
	return nil
}
