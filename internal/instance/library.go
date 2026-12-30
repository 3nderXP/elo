package instance

import (
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

const (
	metadataFile = "instance.conf"

	keyName             = "INSTANCE_NAME"
	keyMinecraftVersion = "MINECRAFT_VERSION"
	keyLoader           = "LOADER"
	keyCreatedAt        = "CREATED_AT"
	keyUsedAt           = "LAST_USED_AT"
	keyNotes            = "NOTES"
	keyManagedPaths     = "MANAGED_PATHS"
)

var contentFolders = []string{"mods", "resourcepacks", "shaderpacks", "config", "saves"}

// Library is the set of instances stored in Elo's home.
type Library struct {
	home storage.Home
	now  func() time.Time
}

func NewLibrary(home storage.Home, now func() time.Time) Library {
	return Library{home: home, now: now}
}

// Create makes an empty instance. The version and the loader may be left empty.
func (l Library) Create(name Name, version MinecraftVersion, loader Loader) error {
	if _, err := settings.Load(l.home); err != nil {
		return err
	}
	if err := name.requireFolderName(); err != nil {
		return err
	}
	metadata, err := l.newMetadata(name, version, loader)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(l.home.InstancesDirectory(), 0o755); err != nil {
		return err
	}

	directory := l.home.InstanceDirectory(string(name))
	err = os.Mkdir(directory, 0o755)
	if errors.Is(err, fs.ErrExist) {
		return AlreadyExistsError{Name: name}
	}
	if err != nil {
		return err
	}
	if err := fill(directory, metadata); err != nil {
		return errors.Join(err, os.RemoveAll(directory))
	}
	return nil
}

func (l Library) newMetadata(name Name, version MinecraftVersion, loader Loader) (storage.Document, error) {
	var metadata storage.Document
	err := errors.Join(
		metadata.Set(keyName, string(name)),
		metadata.Set(keyMinecraftVersion, string(cmp.Or(version, UnknownVersion))),
		metadata.Set(keyLoader, string(cmp.Or(loader, Vanilla))),
		metadata.Set(keyCreatedAt, l.now().UTC().Format(time.RFC3339)),
		metadata.Set(keyNotes, ""),
	)
	return metadata, err
}

func fill(directory string, metadata storage.Document) error {
	for _, folder := range contentFolders {
		if err := os.MkdirAll(filepath.Join(directory, folder), 0o755); err != nil {
			return err
		}
	}
	return metadata.Write(filepath.Join(directory, metadataFile))
}

// List returns the instances sorted by name.
func (l Library) List() ([]Instance, error) {
	current, err := settings.Load(l.home)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(l.home.InstancesDirectory())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	var instances []Instance
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") || !l.isDirectory(Name(entry.Name())) {
			continue
		}
		instance, err := l.read(Name(entry.Name()))
		if err != nil {
			return nil, err
		}
		instance.Active = entry.Name() == current.ActiveInstance()
		instances = append(instances, instance)
	}
	return instances, nil
}

// MetadataFile is the path of the file that describes an instance.
func (l Library) MetadataFile(name Name) string {
	return filepath.Join(l.home.InstanceDirectory(string(name)), metadataFile)
}

func (l Library) read(name Name) (Instance, error) {
	metadata, err := storage.ReadDocument(l.MetadataFile(name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Instance{}, err
	}
	return Instance{
		Name:             name,
		MinecraftVersion: MinecraftVersion(metadata.Value(keyMinecraftVersion)),
		Loader:           Loader(metadata.Value(keyLoader)),
		ModpackSource:    metadata.Value(keyModpackSource),
		CreatedAt:        momentIn(metadata, keyCreatedAt),
		UsedAt:           momentIn(metadata, keyUsedAt),
	}, nil
}

func momentIn(metadata storage.Document, key string) time.Time {
	moment, _ := time.Parse(time.RFC3339, metadata.Value(key))
	return moment
}

// RecordUse remembers when an instance was activated.
func (l Library) RecordUse(name Name) error {
	metadata, err := storage.ReadDocument(l.MetadataFile(name))
	if err != nil {
		return err
	}
	if err := metadata.Set(keyUsedAt, l.now().UTC().Format(time.RFC3339)); err != nil {
		return err
	}
	return metadata.Write(l.MetadataFile(name))
}

// Find returns one instance, or fails with NotFoundError.
func (l Library) Find(name Name) (Instance, error) {
	current, err := settings.Load(l.home)
	if err != nil {
		return Instance{}, err
	}
	if !l.Contains(name) {
		return Instance{}, NotFoundError{Name: name}
	}
	found, err := l.read(name)
	found.Active = string(name) == current.ActiveInstance()
	return found, err
}

// Contains requires the exact name. On disks that ignore letter case, another
// spelling would open the same directory without being recognized as active.
func (l Library) Contains(name Name) bool {
	entries, err := os.ReadDir(l.home.InstancesDirectory())
	return err == nil && l.isDirectory(name) && slices.ContainsFunc(entries, func(entry fs.DirEntry) bool {
		return entry.Name() == string(name)
	})
}

// isDirectory accepts a link to a directory, which users may create to keep an
// instance on another disk.
func (l Library) isDirectory(name Name) bool {
	info, err := os.Stat(l.home.InstanceDirectory(string(name)))
	return err == nil && info.IsDir()
}

// AreSame tells whether two names lead to the same directory.
func (l Library) AreSame(first, second Name) bool {
	if first == second {
		return true
	}
	firstInfo, firstErr := os.Stat(l.home.InstanceDirectory(string(first)))
	secondInfo, secondErr := os.Stat(l.home.InstanceDirectory(string(second)))
	return firstErr == nil && secondErr == nil && os.SameFile(firstInfo, secondInfo)
}

// ManagedPaths returns the paths outside the standard folders that belong to an
// instance, such as the options.txt of a modpack.
func (l Library) ManagedPaths(name Name) ([]string, error) {
	metadata, err := storage.ReadDocument(l.MetadataFile(name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return splitPaths(metadata.Value(keyManagedPaths)), nil
}

func splitPaths(text string) []string {
	return slices.DeleteFunc(strings.Split(text, ","), func(path string) bool { return path == "" })
}

// Contents tells how many things an instance has.
type Contents struct {
	Mods          int
	ResourcePacks int
	Shaders       int
	Worlds        int
}

// OffEnding is in the name of a file that stays in the instance without the game opening it. The
// game reads only .jar and .zip, and other launchers use the same ending.
const OffEnding = ".disabled"

// Contents counts what the game opens and can be read, because it only informs the user.
func (l Library) Contents(name Name) Contents {
	count := func(folder string) int {
		entries, _ := os.ReadDir(filepath.Join(l.home.InstanceDirectory(string(name)), folder))
		opened := slices.DeleteFunc(entries, func(entry fs.DirEntry) bool {
			return strings.HasPrefix(entry.Name(), ".") || strings.EqualFold(filepath.Ext(entry.Name()), OffEnding)
		})
		return len(opened)
	}
	return Contents{
		Mods:          count("mods"),
		ResourcePacks: count("resourcepacks"),
		Shaders:       count("shaderpacks"),
		Worlds:        count("saves"),
	}
}

// Remove deletes an instance for good. It does not know about links: link.Manager
// refuses to remove an instance that is in use.
func (l Library) Remove(name Name) error {
	return errors.Join(
		os.RemoveAll(l.home.InstanceDirectory(string(name))),
		os.RemoveAll(l.home.AddonCacheDirectory(string(name))),
	)
}
