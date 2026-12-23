package instance

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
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
	keyNotes            = "NOTES"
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

func (l Library) Create(name Name, version MinecraftVersion, loader Loader) error {
	if _, err := settings.Load(l.home); err != nil {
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
		metadata.Set(keyMinecraftVersion, string(version)),
		metadata.Set(keyLoader, string(loader)),
		metadata.Set(keyCreatedAt, l.now().UTC().Format(time.RFC3339)),
		metadata.Set(keyNotes, ""),
	)
	return metadata, err
}

func fill(directory string, metadata storage.Document) error {
	for _, folder := range contentFolders {
		if err := os.Mkdir(filepath.Join(directory, folder), 0o755); err != nil {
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
		if strings.HasPrefix(entry.Name(), ".") || !l.contains(Name(entry.Name())) {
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

func (l Library) read(name Name) (Instance, error) {
	metadata, err := storage.ReadDocument(filepath.Join(l.home.InstanceDirectory(string(name)), metadataFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Instance{}, err
	}
	return Instance{
		Name:             name,
		MinecraftVersion: MinecraftVersion(metadata.Value(keyMinecraftVersion)),
		Loader:           Loader(metadata.Value(keyLoader)),
	}, nil
}

// contains accepts a link to a directory, which users may create to keep an
// instance on another disk.
func (l Library) contains(name Name) bool {
	info, err := os.Stat(l.home.InstanceDirectory(string(name)))
	return err == nil && info.IsDir()
}

// Removal is a checked removal that waits for the user's confirmation.
type Removal struct {
	directories []string
}

func (l Library) PlanRemoval(name Name) (Removal, error) {
	current, err := settings.Load(l.home)
	if err != nil {
		return Removal{}, err
	}
	if !l.contains(name) {
		return Removal{}, NotFoundError{Name: name}
	}
	if current.ActiveInstance() == string(name) {
		return Removal{}, ActiveError{Name: name}
	}
	return Removal{directories: []string{
		l.home.InstanceDirectory(string(name)),
		l.home.AddonCacheDirectory(string(name)),
	}}, nil
}

func (r Removal) Apply() error {
	for _, directory := range r.directories {
		if err := os.RemoveAll(directory); err != nil {
			return err
		}
	}
	return nil
}
