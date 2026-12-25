package instance

import "slices"

// Audience tells what the people who receive an instance may have.
type Audience struct {
	IncludesWorlds   bool
	IncludesPersonal bool
}

// Everything is for the owner of the instance.
var Everything = Audience{IncludesWorlds: true, IncludesPersonal: true}

// Includes decides about a file or folder at the top of the instance. It trusts the modpack
// that the instance came from about its own folders.
func (a Audience) Includes(root string, ofModpack []string) bool {
	if root == "saves" {
		return a.IncludesWorlds
	}
	isPersonal := IsPersonal(root) && (IsGameFile(root) || !slices.Contains(ofModpack, root))
	return a.IncludesPersonal || !isPersonal
}
