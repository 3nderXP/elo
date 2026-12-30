package modpack

import (
	"cmp"
	"path/filepath"
	"slices"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/history"
)

// Fate is what the update of a modpack does with a file.
type Fate string

const (
	Added    Fate = "added"
	Replaced Fate = "replaced"
	Removed  Fate = "removed"
	// KeptOwn stays as the user left it, although the modpack changed it.
	KeptOwn Fate = "kept"
	// KeptPinned stays because the user pinned it.
	KeptPinned Fate = "pinned"
	// StaysOut was removed by the user, and does not come back.
	StaysOut Fate = "stays out"
	// TurnedOn was off because it had nothing for the previous version of the game.
	TurnedOn Fate = "turned on"
	// remembered only changes what Elo knows about an addon.
	remembered Fate = "remembered"
)

// Change is one file of the update. Names are for the user.
type Change struct {
	Name string
	Path string
	Fate Fate
	// IsAddon is false for settings and other files.
	IsAddon bool
	// packed is the path inside the modpack, when it is not the one in the instance.
	packed string
	// leaves has the paths that make room.
	leaves []string
	// renames is empty when no file gets another name.
	renames []history.Renaming
	// hash is empty when nothing is placed.
	hash string
	// record is what Elo knows after the change. Without a key, the file is not an addon.
	record  addon.Record
	forgets addon.Key
}

func (c Change) equals(other Change) bool {
	return c.Path == other.Path && c.Fate == other.Fate && c.hash == other.hash &&
		c.record.Key == other.record.Key && c.record.File == other.record.File &&
		c.forgets == other.forgets && slices.Equal(c.leaves, other.leaves)
}

// stays is the same file without a change.
func (c Change) stays(fate Fate) Change {
	return Change{Name: c.Name, Path: c.Path, IsAddon: c.IsAddon, Fate: fate}
}

func (c Change) places() bool { return (c.Fate == Added || c.Fate == Replaced) && c.hash != "" }

func (c Change) source() string { return cmp.Or(c.packed, c.Path) }

// stayingOff keeps an addon off in its new version.
func (c Change) stayingOff() Change {
	file, err := addon.ParseFile(c.Path)
	if err != nil {
		return c
	}
	c.packed, c.Path, c.record.File = c.Path, file.Off().String(), file.Off()
	return c
}

func (c Change) addTo(revision *addon.Revision, staging string) {
	revision.Removed = append(revision.Removed, c.leaves...)
	revision.Renamed = append(revision.Renamed, c.renames...)
	if c.places() {
		revision.Placed = append(revision.Placed, history.Placement{
			Source: filepath.Join(staging, filepath.FromSlash(c.source())), Path: c.Path, SHA512: c.hash,
		})
	}
	if c.record.Key != "" {
		revision.Records = append(revision.Records, c.record)
	}
	if c.forgets != "" {
		revision.Forgotten = append(revision.Forgotten, c.forgets)
	}
}
