// Package storage locates, reads, and writes Elo's own files.
package storage

import (
	"os"
	"path/filepath"
)

// Home is the absolute path of the directory with the user's Elo data.
type Home string

// LocateHome returns the chosen directory, or ~/.elo when none was chosen.
func LocateHome(chosen string) (Home, error) {
	if chosen != "" {
		path, err := filepath.Abs(chosen)
		return Home(path), err
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return Home(filepath.Join(userHome, ".elo")), nil
}

func (h Home) ConfigFile() string         { return h.join("config.conf") }
func (h Home) StateFile() string          { return h.join("state.conf") }
func (h Home) LockFile() string           { return h.join("elo.lock") }
func (h Home) InstancesDirectory() string { return h.join("instances") }
func (h Home) CacheDirectory() string     { return h.join("cache") }
func (h Home) IconsDirectory() string     { return h.join("cache", "icons") }
func (h Home) BackupsDirectory() string   { return h.join("backups", "original") }
func (h Home) GiftsDirectory() string     { return h.join("gifts") }

func (h Home) InstanceDirectory(name string) string {
	return filepath.Join(h.InstancesDirectory(), name)
}

// InstanceIcon is the image that the user chose for an instance.
func (h Home) InstanceIcon(name string) string {
	return filepath.Join(h.InstanceDirectory(name), "icon.png")
}

func (h Home) AddonCacheDirectory(instance string) string {
	return h.join("cache", "addons", instance)
}

func (h Home) join(parts ...string) string {
	return filepath.Join(append([]string{string(h)}, parts...)...)
}
