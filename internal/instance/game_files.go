package instance

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/storage"
)

// PreviousSuffix ends the name of the version that a newer file replaced.
const PreviousSuffix = ".previous"

const optionsFile = "options.txt"

var (
	// settingsFiles are how the player likes to play: keys, video, and the order of the
	// resource packs.
	settingsFiles = []string{optionsFile, "optionsof.txt", "optionsshaders.txt"}
	// gameFiles are where the game and OptiFine keep the choices of the player.
	gameFiles = append(slices.Clone(settingsFiles), "servers.dat")
)

// GameFiles returns the files, beside the standard folders, that every instance has for
// itself. One that has none receives a copy of the ones in use.
func GameFiles() []string { return slices.Clone(gameFiles) }

func SettingsFiles() []string { return slices.Clone(settingsFiles) }

// IsGameFile also finds the other ways to write a name on Windows and macOS, where letter case
// and the dots and spaces at the end do not matter.
func IsGameFile(path string) bool { return slices.Contains(gameFiles, simplified(path)) }

func IsSettingsFile(path string) bool { return slices.Contains(settingsFiles, simplified(path)) }

func simplified(name string) string { return strings.ToLower(strings.TrimRight(name, ". ")) }

// UseDefaultSettings keeps a new instance from receiving a copy of the settings in use.
// The game reads an empty file as every default.
func (l Library) UseDefaultSettings(name Name) error {
	return storage.WriteFile(filepath.Join(l.home.InstanceDirectory(string(name)), optionsFile), nil)
}
