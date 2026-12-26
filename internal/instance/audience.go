package instance

import (
	"bytes"
	"slices"
)

// Audience tells what the people who receive an instance may have. Settings go to everybody,
// because without them the instance is not ready to play.
type Audience struct {
	IncludesWorlds bool
	// IncludesPersonal is about the servers and the maps, which tell where the player has been.
	IncludesPersonal  bool
	LeavesOutSettings bool
}

// Everything is for the owner of the instance.
var Everything = Audience{IncludesWorlds: true, IncludesPersonal: true}

// Includes decides about a file or folder at the top of the instance. It trusts the modpack
// that the instance came from about its own folders.
func (a Audience) Includes(root string, ofModpack []string) bool {
	switch {
	case root == "saves":
		return a.IncludesWorlds
	case IsSettingsFile(root):
		return !a.LeavesOutSettings
	case a.IncludesPersonal:
		return true
	case IsGameFile(root):
		return false
	}
	return !slices.Contains(personalPaths, root) || slices.Contains(ofModpack, root)
}

// lastServer starts the only line of the settings that tells where the player has been.
const lastServer = "lastServer:"

// Redact takes what is personal out of the settings, and leaves the rest as it is.
func (a Audience) Redact(settings []byte) []byte {
	if a.IncludesPersonal {
		return settings
	}
	lines := bytes.SplitAfter(settings, []byte("\n"))
	for i, line := range lines {
		if bytes.HasPrefix(line, []byte(lastServer)) {
			ending := line[len(bytes.TrimRight(line, "\r\n")):]
			lines[i] = append([]byte(lastServer), ending...)
		}
	}
	return bytes.Join(lines, nil)
}
