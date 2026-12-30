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

	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/storage"
)

const (
	keyModpackName          = "MODPACK_NAME"
	keyModpackVersion       = "MODPACK_VERSION"
	keyModpackSource        = "MODPACK_SOURCE"
	keyModpackSourceVersion = "MODPACK_SOURCE_VERSION"
	keyLoaderVersion        = "LOADER_VERSION"
)

// BroughtFile remembers what the installed version of the modpack brought.
const BroughtFile = ".elo-modpack.json"

// Imported describes the modpack that filled an instance.
type Imported struct {
	Target        Target
	LoaderVersion string
	Modpack       string
	Version       string
	Source        string
	SourceVersion string
	// ExtraPaths are the files outside the standard folders.
	ExtraPaths []string
}

// CheckAvailable refuses a name that is in use, even by something else.
func (l Library) CheckAvailable(name Name) error {
	if _, err := l.List(); err != nil {
		return err
	}
	if err := name.requireFolderName(); err != nil {
		return err
	}
	_, err := os.Lstat(l.home.InstanceDirectory(string(name)))
	if err == nil {
		return AlreadyExistsError{Name: name}
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Adopt turns a prepared directory into an instance. The caller must have the lock.
func (l Library) Adopt(name Name, prepared string, imported Imported) error {
	metadata, err := l.newMetadata(name, imported.Target.Version, imported.Target.Loader)
	if err != nil {
		return err
	}
	if err := errors.Join(imported.describe(&metadata), imported.describeLoader(&metadata)); err != nil {
		return err
	}
	return l.publish(name, prepared, metadata)
}

// AdoptDuplicate turns a copy of an instance into another one. The caller must have the
// lock.
func (l Library) AdoptDuplicate(original, name Name, prepared string) error {
	metadata, err := storage.ReadDocument(l.MetadataFile(original))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	err = errors.Join(
		metadata.Set(keyName, string(name)),
		metadata.Set(keyCreatedAt, l.now().UTC().Format(time.RFC3339)),
	)
	if err != nil {
		return err
	}
	brought, err := os.ReadFile(filepath.Join(l.home.InstanceDirectory(string(original)), BroughtFile))
	if err == nil {
		err = storage.WriteFile(filepath.Join(prepared, BroughtFile), brought)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return l.publish(name, prepared, metadata)
}

func (l Library) publish(name Name, prepared string, metadata storage.Document) error {
	// Temporary directories are private, and an instance is not.
	if err := os.Chmod(prepared, 0o755); err != nil {
		return err
	}
	if err := fill(prepared, metadata); err != nil {
		return err
	}
	if err := l.CheckAvailable(name); err != nil {
		return err
	}
	return os.Rename(prepared, l.home.InstanceDirectory(string(name)))
}

// AddModpack records a modpack in an existing instance, and may also change what the
// instance is for. The caller must have the lock.
func (l Library) AddModpack(name Name, imported Imported, decidesTarget bool) error {
	return l.change(name, func(metadata *storage.Document) error {
		imported.addPathsOf(*metadata)
		if err := imported.describe(metadata); err != nil || !decidesTarget {
			return err
		}
		return imported.describeTarget(metadata)
	})
}

// addPathsOf keeps the paths that the instance already has.
func (i *Imported) addPathsOf(metadata storage.Document) {
	paths := slices.Concat(splitPaths(metadata.Value(keyManagedPaths)), i.ExtraPaths)
	slices.Sort(paths)
	i.ExtraPaths = slices.Compact(paths)
}

func (i Imported) describeTarget(metadata *storage.Document) error {
	return errors.Join(
		metadata.Set(keyMinecraftVersion, string(i.Target.Version)),
		metadata.Set(keyLoader, string(i.Target.Loader)),
		i.describeLoader(metadata),
	)
}

// ModpackName is empty when the instance has no modpack, or when it cannot be read.
func (l Library) ModpackName(name Name) string {
	metadata, _ := storage.ReadDocument(l.MetadataFile(name))
	return metadata.Value(keyModpackName)
}

// SetVersion does not touch the addons. The caller must have the lock.
func (l Library) SetVersion(name Name, version MinecraftVersion) error {
	return l.change(name, setVersion(version))
}

func setVersion(version MinecraftVersion) func(*storage.Document) error {
	return func(metadata *storage.Document) error {
		// Each version of the game may need another one.
		metadata.Unset(keyLoaderVersion)
		return metadata.Set(keyMinecraftVersion, string(version))
	}
}

func (l Library) change(name Name, edit func(*storage.Document) error) error {
	metadata, err := l.edited(name, edit)
	if err != nil {
		return err
	}
	return metadata.Write(l.MetadataFile(name))
}

func (l Library) edited(name Name, edit func(*storage.Document) error) (storage.Document, error) {
	metadata, err := storage.ReadDocument(l.MetadataFile(name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return storage.Document{}, err
	}
	err = edit(&metadata)
	return metadata, err
}

// WithVersion returns what SetVersion would write, for a change that can be undone.
func (l Library) WithVersion(name Name, version MinecraftVersion) (history.Document, error) {
	metadata, err := l.edited(name, setVersion(version))
	return asDocument(metadata), err
}

// WithModpack returns the metadata after another version of the modpack takes the place of
// the current one.
func (l Library) WithModpack(name Name, imported Imported) (history.Document, error) {
	metadata, err := l.edited(name, func(metadata *storage.Document) error {
		imported.addPathsOf(*metadata)
		return errors.Join(imported.describe(metadata), imported.describeTarget(metadata))
	})
	return asDocument(metadata), err
}

func asDocument(metadata storage.Document) history.Document {
	return history.Document{Name: metadataFile, After: metadata, Lists: []string{keyManagedPaths}}
}

// Describe returns what is recorded about an instance.
func (l Library) Describe(name Name) (Imported, error) {
	metadata, err := storage.ReadDocument(l.MetadataFile(name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Imported{}, err
	}
	return Imported{
		Target:        Target{Version: MinecraftVersion(metadata.Value(keyMinecraftVersion)), Loader: Loader(metadata.Value(keyLoader))},
		LoaderVersion: metadata.Value(keyLoaderVersion),
		Modpack:       metadata.Value(keyModpackName),
		Version:       metadata.Value(keyModpackVersion),
		Source:        metadata.Value(keyModpackSource),
		SourceVersion: metadata.Value(keyModpackSourceVersion),
		ExtraPaths:    splitPaths(metadata.Value(keyManagedPaths)),
	}, nil
}

// LoaderVersion is empty when it is not known, or when it cannot be read.
func (l Library) LoaderVersion(name Name) string {
	metadata, _ := storage.ReadDocument(l.MetadataFile(name))
	return metadata.Value(keyLoaderVersion)
}

func (i Imported) describeLoader(metadata *storage.Document) error {
	if i.LoaderVersion == "" {
		return nil
	}
	return metadata.Set(keyLoaderVersion, i.LoaderVersion)
}

func (i Imported) describe(metadata *storage.Document) error {
	var err error
	if i.Modpack != "" {
		err = errors.Join(
			metadata.Set(keyModpackName, i.Modpack),
			metadata.Set(keyModpackVersion, i.Version),
			metadata.Set(keyModpackSource, i.Source),
			metadata.Set(keyModpackSourceVersion, i.SourceVersion),
		)
	}
	if len(i.ExtraPaths) == 0 {
		return err
	}
	return cmp.Or(err, metadata.Set(keyManagedPaths, strings.Join(i.ExtraPaths, ",")))
}

// HasNoFiles tells whether nothing was ever put in the instance.
func (l Library) HasNoFiles(name Name) (bool, error) {
	extra, err := l.ManagedPaths(name)
	if err != nil {
		return false, err
	}
	for _, path := range extra {
		if _, err := os.Lstat(filepath.Join(l.home.InstanceDirectory(string(name)), filepath.FromSlash(path))); err == nil {
			return false, nil
		}
	}
	for _, folder := range contentFolders {
		entries, err := os.ReadDir(filepath.Join(l.home.InstanceDirectory(string(name)), folder))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return false, err
		}
		if len(entries) > 0 {
			return false, nil
		}
	}
	return true, nil
}
