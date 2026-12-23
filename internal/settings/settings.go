// Package settings holds the choices that apply to all of Elo.
package settings

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/3nderXP/elo/internal/storage"
)

const (
	keyMinecraftPath     = "MINECRAFT_PATH"
	keyActiveInstance    = "ACTIVE_INSTANCE"
	keyManagedFolders    = "MANAGED_FOLDERS"
	keyPreferredProvider = "PREFERRED_PROVIDER"

	defaultManagedFolders = "mods resourcepacks shaderpacks config saves"
	defaultProvider       = "modrinth"
)

type Settings struct {
	document storage.Document
}

func Load(home storage.Home) (Settings, error) {
	document, err := storage.ReadDocument(home.ConfigFile())
	if errors.Is(err, fs.ErrNotExist) {
		return Settings{}, NotInitializedError{}
	}
	return Settings{document: document}, err
}

func (s Settings) ActiveInstance() string {
	return s.document.Value(keyActiveInstance)
}

// Initialize prepares Elo to manage an existing Minecraft directory and returns
// the directory's real path.
func Initialize(home storage.Home, minecraftPath string) (string, error) {
	minecraftPath, err := realDirectory(minecraftPath)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(home.ConfigFile()); err == nil {
		return "", AlreadyInitializedError{Home: home}
	}
	config, err := initialConfig(minecraftPath)
	if err != nil {
		return "", err
	}
	if err := createLayout(home); err != nil {
		return "", err
	}
	// Written last: Elo counts as initialized once this file exists.
	return minecraftPath, config.Write(home.ConfigFile())
}

func realDirectory(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return "", DirectoryNotFoundError{Path: path}
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(absolute)
}

func initialConfig(minecraftPath string) (storage.Document, error) {
	var config storage.Document
	err := errors.Join(
		config.Set(keyMinecraftPath, minecraftPath),
		config.Set(keyActiveInstance, ""),
		config.Set(keyManagedFolders, defaultManagedFolders),
		config.Set(keyPreferredProvider, defaultProvider),
	)
	return config, err
}

func createLayout(home storage.Home) error {
	for _, directory := range []string{home.InstancesDirectory(), home.BackupsDirectory()} {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			return err
		}
	}
	// An existing state file may describe links that still have to be restored.
	state, err := os.OpenFile(home.StateFile(), os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	return state.Close()
}
