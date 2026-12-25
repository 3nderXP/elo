package addon

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/storage"
)

const (
	registryFile = "addons.conf"
	// oldRegistryFile is a copy of the file from before the format below.
	oldRegistryFile = "addons.conf.before-v0.9.0"

	keyAddons = "addon_ids"
	keyFormat = "addons_format"

	// currentFormat has the origin and all the relations of each addon.
	currentFormat = "2"

	suffixSlug          = "_slug"
	suffixName          = "_name"
	suffixReleaseID     = "_version_id"
	suffixReleaseNumber = "_version_number"
	suffixFileName      = "_filename"
	suffixSHA512        = "_sha512"
	suffixType          = "_type"
	// suffixIsDependency is only for older versions of Elo, which do not know the origin.
	suffixIsDependency = "_is_dependency"
	suffixOrigin       = "_origin"
	suffixDependencies = "_dependencies"
	suffixOptional     = "_optional"
	suffixIncompatible = "_incompatible"
	suffixEmbedded     = "_embedded"
	suffixIsLibrary    = "_is_library"
	suffixIsPinned     = "_is_pinned"
)

// Origin tells why an addon is in the instance.
type Origin string

const (
	Chosen      Origin = "user"
	FromModpack Origin = "modpack"
	Needed      Origin = "dependency"
)

// strongest keeps a cleanup from deleting what the user asked for.
func strongest(origins ...Origin) Origin {
	for _, origin := range []Origin{Chosen, FromModpack} {
		if slices.Contains(origins, origin) {
			return origin
		}
	}
	return Needed
}

// Record is what Elo knows about a file that it manages.
type Record struct {
	Key           Key
	Slug          string
	Name          string
	ReleaseID     string
	ReleaseNumber string
	File          File
	SHA512        string
	Origin        Origin
	Relations
	// IsPinned keeps the addon at its version.
	IsPinned bool
	// IsLibrary tells that it only serves other addons.
	IsLibrary bool
}

// Relations are what a provider says about other addons.
type Relations struct {
	Dependencies []Key
	Optional     []Key
	Incompatible []Key
	Embedded     []Key
	// knowsDependencies is false in files of modpacks, until a provider is asked.
	knowsDependencies bool
	// knowsAll is false in records of the first format, which had only the dependencies.
	knowsAll bool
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
	read := registryFrom(document)
	read.path = path
	return read, nil
}

func registryFrom(document storage.Document) registry {
	values := document.Values()
	read := registry{document: document}
	for _, key := range splitKeys(values[keyAddons]) {
		read.records = append(read.records, recordFrom(values, key))
	}
	return read
}

func recordFrom(values map[string]string, key Key) Record {
	value := func(suffix string) string { return values[string(key)+suffix] }
	keys := func(suffix string) []Key { return splitKeys(value(suffix)) }
	_, knowsDependencies := values[string(key)+suffixDependencies]
	_, knowsAll := values[string(key)+suffixOptional]
	record := Record{
		Key:           key,
		Slug:          value(suffixSlug),
		Name:          value(suffixName),
		ReleaseID:     value(suffixReleaseID),
		ReleaseNumber: value(suffixReleaseNumber),
		File:          File{Type: Type(value(suffixType)), Name: value(suffixFileName)},
		SHA512:        value(suffixSHA512),
		Origin:        Origin(value(suffixOrigin)),
		IsPinned:      value(suffixIsPinned) == "true",
		IsLibrary:     value(suffixIsLibrary) == "true",
		Relations: Relations{
			Dependencies: keys(suffixDependencies), Optional: keys(suffixOptional),
			Incompatible: keys(suffixIncompatible), Embedded: keys(suffixEmbedded),
			knowsDependencies: knowsDependencies, knowsAll: knowsAll,
		},
	}
	if record.Origin == "" {
		record.Origin = record.oldOrigin(value(suffixIsDependency) == "true")
	}
	return record
}

// oldOrigin finds the origin in a record of the first format. Files of modpacks had the
// name of the file, and a version even without a provider.
func (r Record) oldOrigin(isDependency bool) Origin {
	if isDependency {
		return Needed
	}
	if r.Name == r.File.Name && r.ReleaseID != localSource {
		return FromModpack
	}
	return Chosen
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
	problems := []error{r.setKeys()}
	values := record.values()
	for _, suffix := range suffixes() {
		value, isKnown := values[suffix]
		if !isKnown {
			r.document.Unset(string(record.Key) + suffix)
			continue
		}
		problems = append(problems, r.document.Set(string(record.Key)+suffix, value))
	}
	return errors.Join(problems...)
}

func suffixes() []string {
	return []string{
		suffixSlug, suffixName, suffixReleaseID, suffixReleaseNumber, suffixFileName,
		suffixSHA512, suffixType, suffixIsDependency, suffixOrigin, suffixIsPinned,
		suffixDependencies, suffixOptional, suffixIncompatible, suffixEmbedded, suffixIsLibrary,
	}
}

func (r Record) values() map[string]string {
	values := map[string]string{
		suffixSlug:          r.Slug,
		suffixName:          r.Name,
		suffixReleaseID:     r.ReleaseID,
		suffixReleaseNumber: r.ReleaseNumber,
		suffixFileName:      r.File.Name,
		suffixSHA512:        r.SHA512,
		suffixType:          string(r.File.Type),
		suffixIsDependency:  strconv.FormatBool(r.Origin == Needed),
		suffixOrigin:        string(r.Origin),
		suffixIsPinned:      strconv.FormatBool(r.IsPinned),
	}
	if r.knowsDependencies {
		values[suffixDependencies] = joinKeys(r.Dependencies)
	}
	if r.knowsAll {
		values[suffixOptional] = joinKeys(r.Optional)
		values[suffixIncompatible] = joinKeys(r.Incompatible)
		values[suffixEmbedded] = joinKeys(r.Embedded)
		values[suffixIsLibrary] = strconv.FormatBool(r.IsLibrary)
	}
	return values
}

func (r *registry) remove(key Key) error {
	r.records = slices.DeleteFunc(r.records, func(record Record) bool { return record.Key == key })
	for _, suffix := range suffixes() {
		r.document.Unset(string(key) + suffix)
	}
	return r.setKeys()
}

func (r *registry) setKeys() error {
	return r.document.Set(keyAddons, joinKeys(keysOf(r.records)))
}

// write is for changes of what Elo knows. The ones that move files go through commit.
func (r registry) write() error {
	if err := r.upgrade(); err != nil {
		return err
	}
	return r.document.Write(r.path)
}

// upgrade writes the origins that were found in a registry of the first format, and keeps
// a copy of it.
func (r *registry) upgrade() error {
	if r.document.Value(keyFormat) == currentFormat {
		return nil
	}
	content, err := os.ReadFile(r.path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	copied := filepath.Join(filepath.Dir(r.path), oldRegistryFile)
	if _, err := os.Lstat(copied); len(content) > 0 && errors.Is(err, fs.ErrNotExist) {
		if err := storage.WriteFile(copied, content); err != nil {
			return err
		}
	}
	for _, record := range r.records {
		if err := r.put(record); err != nil {
			return err
		}
	}
	return r.document.Set(keyFormat, currentFormat)
}

func (r registry) asDocument() (history.Document, error) {
	err := r.upgrade()
	return history.Document{Name: registryFile, After: r.document, Lists: []string{keyAddons}}, err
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
