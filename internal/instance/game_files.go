package instance

import "slices"

// PreviousSuffix ends the name of the version that a newer file replaced.
const PreviousSuffix = ".previous"

// gameFiles are where the game and OptiFine keep the choices of the player.
var gameFiles = []string{"options.txt", "optionsof.txt", "optionsshaders.txt", "servers.dat"}

// GameFiles returns the files, beside the standard folders, that every instance has for
// itself. One that has none receives a copy of the ones in use.
func GameFiles() []string { return slices.Clone(gameFiles) }

func IsGameFile(path string) bool { return slices.Contains(gameFiles, path) }
