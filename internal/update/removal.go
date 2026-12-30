package update

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/3nderXP/elo/internal/storage"
)

// Removal takes the program out of the computer. The links of Minecraft must be undone
// before it is applied, because nothing can undo them later.
type Removal struct {
	// Data is the directory with the instances, and DeletesData tells its fate.
	Data        storage.Home
	DeletesData bool

	installation Installation
	manifest     manifest
	desktop      Desktop
}

// PlanRemoval checks that everything belongs to Elo. Without data to delete, a purge only
// removes the program.
func (i Installation) PlanRemoval(data storage.Home, purges bool, desktop Desktop) (Removal, error) {
	saved, err := i.readManifest()
	if err != nil {
		return Removal{}, err
	}
	planned := Removal{Data: data, installation: i, manifest: saved, desktop: desktop}
	if !i.owns(planned.command()) {
		return Removal{}, OccupiedPathError{Path: planned.command()}
	}
	if purges && isInitialized(data) {
		planned.DeletesData = true
		return planned, requireOwnDirectory(data)
	}
	if storage.Overlap(string(data), i.root) {
		return Removal{}, DataInsideError{Path: string(data)}
	}
	return planned, nil
}

func (r Removal) command() string { return filepath.Join(r.manifest.commandFolder, ProgramName) }

func isInitialized(data storage.Home) bool {
	_, err := os.Stat(data.ConfigFile())
	return err == nil
}

func requireOwnDirectory(data storage.Home) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	path := filepath.Clean(string(data))
	if path == filepath.Dir(path) || path == filepath.Clean(home) {
		return UnsafeHomeError{Path: path}
	}
	return nil
}

// Apply deletes only what Elo creates, and returns the directories that still have
// something else.
func (r Removal) Apply() (left []string, err error) {
	if err := errors.Join(r.desktop.Remove(r.manifest.shortcut), r.desktop.RemoveCommands(r.manifest.commandFolder)); err != nil {
		return nil, err
	}
	if err := errors.Join(r.installation.dropTrials(), r.installation.remove(r.command())); err != nil {
		return nil, err
	}
	directories := []string{r.installation.root}
	if r.DeletesData {
		if err := r.deleteData(); err != nil {
			return nil, err
		}
		directories = append(directories, string(r.Data))
	}
	return slices.DeleteFunc(directories, wasEmpty), nil
}

// wasEmpty deletes a directory only when nothing is left in it.
func wasEmpty(directory string) bool {
	err := os.Remove(directory)
	return err == nil || errors.Is(err, fs.ErrNotExist)
}

func (r Removal) deleteData() error {
	data := r.Data
	return removeAll([]string{
		data.InstancesDirectory(), data.CacheDirectory(), filepath.Dir(data.BackupsDirectory()),
		data.GiftsDirectory(),
		data.StateFile(), data.LockFile(), data.ConfigFile(),
	})
}

func removeAll(paths []string) error {
	for _, path := range paths {
		if err := os.RemoveAll(path); err != nil {
			return err
		}
	}
	return nil
}
