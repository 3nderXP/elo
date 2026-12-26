// Package settings holds the choices that apply to all of Elo.
package settings

import (
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/storage"
)

const (
	keyMinecraftPath     = "MINECRAFT_PATH"
	keyActiveInstance    = "ACTIVE_INSTANCE"
	keyManagedFolders    = "MANAGED_FOLDERS"
	keyPreferredProvider = "PREFERRED_PROVIDER"
	keyPreferredChannel  = "PREFERRED_CHANNEL"
	keyLauncher          = "LAUNCHER"

	defaultManagedFolders = "mods resourcepacks shaderpacks config " + SavesFolder
	defaultProvider       = "modrinth"
)

// SavesFolder has the worlds of the user, so it is always managed.
const SavesFolder = "saves"

type Settings struct {
	file     string
	document storage.Document
}

func Load(home storage.Home) (Settings, error) {
	document, err := storage.ReadDocument(home.ConfigFile())
	if errors.Is(err, fs.ErrNotExist) {
		return Settings{}, NotInitializedError{}
	}
	return Settings{file: home.ConfigFile(), document: document}, err
}

func (s Settings) ActiveInstance() string {
	return s.document.Value(keyActiveInstance)
}

func SetActiveInstance(home storage.Home, name string) error {
	return change(home, keyActiveInstance, name)
}

func (s Settings) PreferredProvider() string {
	return cmp.Or(s.document.Value(keyPreferredProvider), defaultProvider)
}

func SetPreferredProvider(home storage.Home, name string) error {
	return change(home, keyPreferredProvider, name)
}

// PreferredChannel is empty until the user chooses one.
func (s Settings) PreferredChannel() string {
	return s.document.Value(keyPreferredChannel)
}

func SetPreferredChannel(home storage.Home, name string) error {
	return change(home, keyPreferredChannel, name)
}

// Launcher is the path of the program that opens the game. It is empty until the user
// chooses one.
func (s Settings) Launcher() string {
	return s.document.Value(keyLauncher)
}

// SetLauncher needs the lock.
func SetLauncher(home storage.Home, path string) error {
	return change(home, keyLauncher, path)
}

// SetMinecraftDirectory changes the directory that Elo manages, and returns its real
// path. The caller must have the lock and know that nothing is managed in the old one.
func SetMinecraftDirectory(home storage.Home, path string) (string, error) {
	path, err := usableDirectory(home, path)
	if err != nil {
		return "", err
	}
	return path, change(home, keyMinecraftPath, path)
}

func change(home storage.Home, key, value string) error {
	current, err := Load(home)
	if err != nil {
		return err
	}
	if err := current.document.Set(key, value); err != nil {
		return err
	}
	return current.document.Write(current.file)
}

func (s Settings) MinecraftDirectory() (string, error) {
	path := s.document.Value(keyMinecraftPath)
	if path == "" {
		return "", MinecraftPathMissingError{File: s.file}
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		return "", DirectoryNotFoundError{Path: path}
	}
	return path, nil
}

func (s Settings) ManagedFolders() []string {
	folders := strings.Fields(cmp.Or(s.document.Value(keyManagedFolders), defaultManagedFolders))
	if slices.Contains(folders, SavesFolder) {
		return folders
	}
	return append(folders, SavesFolder)
}

// Initialize prepares Elo to manage an existing Minecraft directory and returns
// the directory's real path.
func Initialize(home storage.Home, minecraftPath string) (string, error) {
	minecraftPath, err := usableDirectory(home, minecraftPath)
	if err != nil {
		return "", err
	}
	return minecraftPath, initialize(home, minecraftPath)
}

// InitializeWithoutMinecraft is for who does not have the game yet. Everything works,
// except what needs its directory.
func InitializeWithoutMinecraft(home storage.Home) error { return initialize(home, "") }

func initialize(home storage.Home, minecraftPath string) error {
	if IsInitialized(home) {
		return AlreadyInitializedError{Home: home}
	}
	config, err := initialConfig(minecraftPath)
	if err != nil {
		return err
	}
	if err := createLayout(home); err != nil {
		return err
	}
	// Written last: Elo counts as initialized once this file exists.
	return config.Write(home.ConfigFile())
}

func IsInitialized(home storage.Home) bool {
	_, err := os.Stat(home.ConfigFile())
	return err == nil
}

// WaitsForMinecraft tells that the user went on without the game.
func WaitsForMinecraft(home storage.Home) bool {
	current, err := Load(home)
	return err == nil && current.document.Value(keyMinecraftPath) == ""
}

// usableDirectory refuses a directory that shares files with Elo's own.
func usableDirectory(home storage.Home, path string) (string, error) {
	path, err := realDirectory(path)
	if err != nil {
		return "", err
	}
	if storage.Overlap(path, string(home)) {
		return "", storage.OverlapError{Path: path, Other: string(home)}
	}
	return path, nil
}

func realDirectory(path string) (string, error) {
	path, err := expandHome(path)
	if err != nil {
		return "", err
	}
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

// expandHome does what a shell does with an unquoted "~", because a path typed in
// the interactive interface never goes through a shell.
func expandHome(path string) (string, error) {
	rest, found := strings.CutPrefix(path, "~")
	if !found || (rest != "" && !os.IsPathSeparator(rest[0])) {
		return path, nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, rest), err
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
