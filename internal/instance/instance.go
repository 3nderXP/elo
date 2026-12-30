// Package instance manages the life of Minecraft instances.
package instance

import (
	"regexp"
	"time"
)

const (
	UnknownVersion MinecraftVersion = "unknown"
	UnknownLoader  Loader           = "unknown"
	Vanilla        Loader           = "vanilla"
)

// CommonLoaders returns the loaders to suggest. An instance accepts any other.
func CommonLoaders() []Loader {
	return []Loader{Vanilla, "fabric", "forge", "neoforge", "quilt"}
}

type (
	Name             string
	MinecraftVersion string
	Loader           string
)

type Instance struct {
	Name             Name
	MinecraftVersion MinecraftVersion
	Loader           Loader
	Active           bool
	// ModpackSource is the key of the modpack in its provider. It is empty when the
	// instance came from a file or has no modpack.
	ModpackSource string
	// CreatedAt and UsedAt are zero when nobody knows.
	CreatedAt time.Time
	UsedAt    time.Time
}

func (i Instance) Target() Target {
	return Target{Version: i.MinecraftVersion, Loader: i.Loader}
}

// The name becomes a directory, so it must not be able to form another path.
var validName = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// reservedName follows https://learn.microsoft.com/en-us/windows/win32/fileio/naming-a-file
var reservedName = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9]|lpt[0-9])$`)

// requireFolderName is for new instances on any system, because they also go to other computers. One
// that already exists keeps its name.
func (n Name) requireFolderName() error {
	if reservedName.MatchString(string(n)) {
		return ReservedNameError{Name: n}
	}
	return nil
}

func ParseName(text string) (Name, error) {
	if !validName.MatchString(text) {
		return "", InvalidNameError{Text: text}
	}
	return Name(text), nil
}
