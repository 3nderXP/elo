package modpack

import (
	"maps"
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
	// leaves has the paths that make room.
	leaves []string
	hash   string
	// record is what Elo knows after the change. Without a key, the file is not an addon.
	record  addon.Record
	forgets addon.Key
}

func (c Change) equals(other Change) bool {
	return c.Path == other.Path && c.Fate == other.Fate && c.hash == other.hash &&
		c.record.Key == other.record.Key && c.forgets == other.forgets && slices.Equal(c.leaves, other.leaves)
}

func (c Change) places() bool { return (c.Fate == Added || c.Fate == Replaced) && c.hash != "" }

func (c Change) addTo(revision *addon.Revision, staging string) {
	revision.Removed = append(revision.Removed, c.leaves...)
	if c.places() {
		revision.Placed = append(revision.Placed, history.Placement{
			Source: filepath.Join(staging, filepath.FromSlash(c.Path)), Path: c.Path, SHA512: c.hash,
		})
	}
	if c.record.Key != "" {
		revision.Records = append(revision.Records, c.record)
	}
	if c.forgets != "" {
		revision.Forgotten = append(revision.Forgotten, c.forgets)
	}
}

// decide only reads, so it can be repeated right before the change.
func (u Update) decide() ([]Change, error) {
	installed, err := u.manager.addons.List(u.Instance)
	if err != nil {
		return nil, err
	}
	managed := map[addon.Key]addon.Installed{}
	for _, found := range installed {
		if found.State != addon.External {
			managed[found.Key] = found
		}
	}
	changes, err := u.newAddons(managed)
	if err != nil {
		return nil, err
	}
	changes = append(changes, u.droppedAddons(managed)...)
	files, err := u.files()
	return slices.DeleteFunc(append(changes, files...), func(change Change) bool { return change.Fate == "" }), err
}

func (u Update) newAddons(managed map[addon.Key]addon.Installed) ([]Change, error) {
	var changes []Change
	for _, record := range u.Pack.records(u.manager.host) {
		current, found := managed[record.Key]
		if !found {
			change, err := u.newAddon(record)
			if err != nil {
				return nil, err
			}
			changes = append(changes, change)
			continue
		}
		change, err := u.knownAddon(current, record)
		if err != nil {
			return nil, err
		}
		changes = append(changes, change)
	}
	return changes, nil
}

func (u Update) newAddon(record addon.Record) (Change, error) {
	change := Change{Name: record.Name, Path: record.File.String(), IsAddon: true, Fate: StaysOut}
	if _, wasThere := u.before.Addons[record.Key]; wasThere {
		return change, nil
	}
	return u.place(change, record)
}

// place puts an addon where the user may have another file.
func (u Update) place(change Change, record addon.Record) (Change, error) {
	existing, err := hashAt(u.path(change.Path))
	if err != nil {
		return change, err
	}
	change.record, change.hash = record, record.SHA512
	if change.Fate == StaysOut {
		change.Fate = Added
	}
	isLeaving := slices.Contains(change.leaves, change.Path)
	switch {
	case existing == "" || isLeaving:
		return change, nil
	case existing == record.SHA512:
		change.hash = ""
		return change, nil
	case u.replacesOwn:
		change.Fate, change.leaves = Replaced, append(change.leaves, change.Path)
		return change, nil
	}
	return Change{Name: change.Name, Path: change.Path, IsAddon: true, Fate: KeptOwn}, nil
}

func (u Update) knownAddon(current addon.Installed, record addon.Record) (Change, error) {
	change := Change{Name: current.Name, Path: record.File.String(), IsAddon: true}
	before, wasThere := u.before.Addons[record.Key]
	isOwn := current.Origin == addon.Chosen && !wasThere
	switch {
	case current.State == addon.Managed && current.SHA512 == record.SHA512:
		return change, nil
	case current.State == addon.Missing:
		change.Fate = StaysOut
		return change, nil
	// The user has another version, and the modpack did not change its own.
	case wasThere && before == record.SHA512:
		return change, nil
	case current.IsPinned:
		change.Path, change.Fate = current.File.String(), KeptPinned
		return change, nil
	case (isOwn || current.State == addon.Modified) && !u.replacesOwn:
		change.Path, change.Fate = current.File.String(), KeptOwn
		return change, nil
	}
	record.Origin = current.Origin
	change.Fate, change.leaves = Replaced, []string{current.File.String()}
	return u.place(change, record)
}

// droppedAddons finds what the other version does not have anymore.
func (u Update) droppedAddons(managed map[addon.Key]addon.Installed) []Change {
	var changes []Change
	leaving := map[addon.Key]bool{}
	for key, current := range managed {
		_, stays := u.after.Addons[key]
		_, wasThere := u.before.Addons[key]
		leaving[key] = !stays && current.Origin == addon.FromModpack && (wasThere || !u.KnowsInstalled)
	}
	for _, key := range slices.Sorted(maps.Keys(managed)) {
		if leaving[key] {
			changes = append(changes, u.droppedAddon(managed[key], isNeeded(key, managed, leaving)))
		}
	}
	return changes
}

func isNeeded(key addon.Key, managed map[addon.Key]addon.Installed, leaving map[addon.Key]bool) bool {
	for other, current := range managed {
		if !leaving[other] && slices.Contains(current.Dependencies, key) {
			return true
		}
	}
	return false
}

func (u Update) droppedAddon(current addon.Installed, isNeeded bool) Change {
	change := Change{Name: current.Name, Path: current.File.String(), IsAddon: true}
	if isNeeded {
		change.Fate, change.record = remembered, current.Record
		change.record.Origin = addon.Needed
		return change
	}
	if current.State == addon.Missing {
		change.Fate, change.forgets = remembered, current.Key
		return change
	}
	if current.IsPinned {
		change.Fate = KeptPinned
		return change
	}
	if current.State == addon.Modified && !u.replacesOwn {
		change.Fate = KeptOwn
		return change
	}
	change.Fate, change.forgets, change.leaves = Removed, current.Key, []string{change.Path}
	return change
}

func (u Update) files() ([]Change, error) {
	paths := slices.Collect(maps.Keys(u.after.Files))
	for path := range u.before.Files {
		if _, stays := u.after.Files[path]; !stays {
			paths = append(paths, path)
		}
	}
	slices.Sort(paths)
	var changes []Change
	for _, path := range paths {
		current, err := hashAt(u.path(path))
		if err != nil {
			return nil, err
		}
		change := Change{Name: path, Path: path, Fate: u.fateOf(path, current)}
		if change.Fate == Added || change.Fate == Replaced {
			change.hash = u.after.Files[path]
		}
		if change.Fate == Replaced || change.Fate == Removed {
			change.leaves = []string{path}
		}
		changes = append(changes, change)
	}
	return changes, nil
}

// fateOf is empty for what does not change.
func (u Update) fateOf(path, current string) Fate {
	before, wasThere := u.before.Files[path]
	after, stays := u.after.Files[path]
	isUntouched := current == before || u.replacesOwn
	switch {
	case current == after || (wasThere && before == after):
		return ""
	case current == "" && wasThere:
		return StaysOut
	case current == "":
		return Added
	case stays && isUntouched:
		return Replaced
	case isUntouched:
		return Removed
	}
	return KeptOwn
}

func (u Update) path(relative string) string {
	return filepath.Join(u.manager.directory(u.Instance), filepath.FromSlash(relative))
}
