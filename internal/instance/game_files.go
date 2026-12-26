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

// gameFiles are where the game and OptiFine keep the choices of the player.
var gameFiles = []string{optionsFile, "optionsof.txt", "optionsshaders.txt", "servers.dat"}

// GameFiles returns the files, beside the standard folders, that every instance has for
// itself. One that has none receives a copy of the ones in use.
func GameFiles() []string { return slices.Clone(gameFiles) }

// IsGameFile also finds the other ways to write a name on Windows and macOS, where letter case
// and the dots and spaces at the end do not matter.
func IsGameFile(path string) bool {
	name := strings.ToLower(strings.TrimRight(path, ". "))
	return slices.Contains(gameFiles, name)
}

// UseDefaultSettings keeps a new instance from receiving a copy of the settings in use.
// The game reads an empty file as every default.
func (l Library) UseDefaultSettings(name Name) error {
	return storage.WriteFile(filepath.Join(l.home.InstanceDirectory(string(name)), optionsFile), nil)
}
