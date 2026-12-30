package modpack

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/history"
)

// decision works out an update, one path at a time: first the addons, and then every other
// file. A path has only one change.
type decision struct {
	Update
	managed []addon.Installed
	byHand  []addon.Installed
	// settled has the paths that are decided, in lower case.
	settled map[string]bool
	changes []Change
}

// decide only reads, so it can be repeated right before the change.
func (u Update) decide() ([]Change, error) {
	installed, err := u.manager.addons.List(u.Instance)
	if err != nil {
		return nil, err
	}
	d := decision{Update: u, settled: map[string]bool{}}
	for _, found := range installed {
		if found.State == addon.External {
			d.byHand = append(d.byHand, found)
			continue
		}
		d.managed = append(d.managed, found)
	}
	for _, step := range []func() error{d.wantedAddons, d.addonsThatBecameFiles, d.droppedAddons, d.files} {
		if err := step(); err != nil {
			return nil, err
		}
	}
	return d.changes, nil
}

func (d *decision) add(change Change) { d.changes = append(d.changes, change) }

func (d *decision) settle(paths ...string) {
	for _, path := range paths {
		d.settled[strings.ToLower(path)] = true
	}
}

func (d *decision) isSettled(path string) bool { return d.settled[strings.ToLower(path)] }

func (d *decision) wantedAddons() error {
	for _, record := range d.Pack.records() {
		current, isInstalled := d.installedAs(record)
		if !isInstalled {
			if err := d.newAddon(record); err != nil {
				return err
			}
			continue
		}
		if err := d.knownAddon(current, record.File.String(), record); err != nil {
			return err
		}
	}
	return nil
}

// installedAs also finds an addon by its path, because it gets another identity when the user
// recognizes it, or when the modpack downloads it from another place.
func (d *decision) installedAs(record addon.Record) (addon.Installed, bool) {
	at := slices.IndexFunc(d.managed, func(current addon.Installed) bool { return current.Key == record.Key })
	if at < 0 {
		at = slices.IndexFunc(d.managed, func(current addon.Installed) bool {
			_, isWanted := d.after.Addons[current.Key]
			return !isWanted && d.isSamePath(current.File.On().String(), record.File.String())
		})
	}
	if at < 0 {
		return addon.Installed{}, false
	}
	return d.managed[at], true
}

// addonsThatBecameFiles come inside the other version, instead of from a provider.
func (d *decision) addonsThatBecameFiles() error {
	for _, current := range d.managed {
		if d.isSettled(current.File.String()) {
			continue
		}
		wanted, isWanted := d.after.find(current.File.On().String(), d.isSamePath)
		if !isWanted {
			continue
		}
		if err := d.knownAddon(current, wanted, addon.Record{}); err != nil {
			return err
		}
	}
	return nil
}

// knownAddon receives a record without a key when the other version has only a file.
func (d *decision) knownAddon(current addon.Installed, wanted string, record addon.Record) error {
	d.settle(wanted, current.File.String())
	hash := d.after.Files[wanted]
	before, wasThere := d.broughtAs(current)
	change := Change{Name: current.Name, Path: wanted, IsAddon: true}
	own := change
	own.Path = current.File.String()
	switch {
	case current.State == addon.Managed && current.SHA512 == hash && current.IsWaiting() && current.OffFor != d.Pack.Target.Version:
		return d.turnOn(current, record)
	case current.State == addon.Managed && current.SHA512 == hash:
		d.identify(current, record)
		return nil
	case current.State == addon.Missing:
		d.add(change.stays(StaysOut))
		return nil
	// The user has another version, and the modpack did not change its own.
	case wasThere && before == hash:
		return nil
	case current.IsPinned:
		d.add(own.stays(KeptPinned))
		return nil
	case d.isOwn(current) && !d.replacesOwn:
		d.add(own.stays(KeptOwn))
		return nil
	}
	change.Fate, change.hash, change.leaves = Replaced, hash, []string{own.Path}
	if record.Key != current.Key {
		change.forgets = current.Key
	}
	if record.Key != "" {
		change.record = inheriting(record, current)
	}
	if current.File.IsOff() && !current.IsWaiting() {
		change = change.stayingOff()
	}
	return d.place(change)
}

// turnOn is for an addon that the other version of the modpack has for its version of the game.
func (d *decision) turnOn(current addon.Installed, record addon.Record) error {
	change := Change{Name: current.Name, Path: current.File.On().String(), IsAddon: true, Fate: TurnedOn, record: current.Record}
	existing, err := d.at(change.Path)
	if err != nil {
		return err
	}
	if !existing.isNothing() {
		d.add(change.stays(KeptOwn))
		return nil
	}
	if record.Key != "" && !record.Key.IsLocal() && current.Key.IsLocal() {
		change.record, change.forgets = inheriting(record, current), current.Key
	}
	change.record.File, change.record.OffFor = current.File.On(), ""
	change.renames = []history.Renaming{{From: current.File.String(), To: change.Path}}
	d.add(change)
	return nil
}

// identify prefers the project of a provider to a file that nobody knows.
func (d *decision) identify(current addon.Installed, record addon.Record) {
	if record.Key == "" || record.Key.IsLocal() || !current.Key.IsLocal() {
		return
	}
	known := inheriting(record, current)
	known.File, known.OffFor = current.File, current.OffFor
	d.add(Change{
		Name: current.Name, Path: current.File.String(), IsAddon: true, Fate: remembered,
		record: known, forgets: current.Key,
	})
}

func inheriting(record addon.Record, current addon.Installed) addon.Record {
	if current.Origin == addon.Chosen {
		record.Origin = addon.Chosen
	}
	return record
}

// place finds room for an addon, where the user may have another file.
func (d *decision) place(change Change) error {
	existing, err := d.at(change.Path)
	if err != nil {
		return err
	}
	isLeaving := slices.ContainsFunc(change.leaves, func(leaving string) bool { return d.isSamePath(leaving, change.Path) })
	switch {
	case isLeaving || existing.isNothing():
	case existing.hash == change.hash:
		change.hash = ""
	case existing.isInTheWay || !d.replacesOwn:
		change = change.stays(KeptOwn)
	default:
		change.leaves = append(change.leaves, change.Path)
	}
	d.add(change)
	return nil
}

func (d *decision) newAddon(record addon.Record) error {
	change := Change{Name: record.Name, Path: record.File.String(), IsAddon: true, Fate: Added, hash: record.SHA512, record: record}
	d.settle(change.Path)
	existing, err := d.at(change.Path)
	if err != nil {
		return err
	}
	_, wasAddon := d.before.Addons[record.Key]
	before, wasThere := d.before.Files[change.Path]
	switch {
	case existing.isInTheWay:
		change = change.stays(KeptOwn)
	case existing.hash == record.SHA512:
		change.Fate, change.hash = remembered, ""
	case existing.isNothing() && (wasAddon || wasThere):
		change = change.stays(StaysOut)
	case existing.isNothing():
		return d.addUnlessByHand(change)
	case (wasThere && existing.hash == before) || d.replacesOwn:
		change.Fate, change.leaves = Replaced, []string{change.Path}
	default:
		change = change.stays(KeptOwn)
	}
	d.add(change)
	return nil
}

// addUnlessByHand does not bring a mod that the user has with another file name.
func (d *decision) addUnlessByHand(change Change) error {
	for _, other := range d.byHand {
		if other.File.Type != change.record.File.Type {
			continue
		}
		hash, err := hashAt(d.path(other.File.String()))
		if err != nil {
			return err
		}
		if hash == change.hash {
			change.Fate, change.hash = remembered, ""
			change.record.File, change.record.Origin = other.File, addon.Chosen
			break
		}
	}
	d.add(change)
	return nil
}

// broughtAs finds what the installed version had for an addon.
func (d *decision) broughtAs(current addon.Installed) (hash string, wasThere bool) {
	if location, found := d.before.Addons[current.Key]; found {
		return d.before.Files[location], true
	}
	if hash, found := d.before.Files[current.File.On().String()]; found {
		return hash, true
	}
	isThere := slices.Contains(slices.Collect(maps.Values(d.before.Files)), current.SHA512)
	return current.SHA512, isThere
}

// isOwn tells that the user has something else than what the modpack brought.
func (d *decision) isOwn(current addon.Installed) bool {
	if current.State == addon.Modified {
		return true
	}
	if hash, wasThere := d.broughtAs(current); wasThere {
		return current.SHA512 != hash
	}
	return current.Origin == addon.Chosen
}

// droppedAddons finds what the other version does not have anymore.
func (d *decision) droppedAddons() error {
	users, err := d.manager.addons.Users(d.Instance)
	if err != nil {
		return err
	}
	leaving := map[string]addon.Installed{}
	for _, current := range d.managed {
		if d.isSettled(current.File.String()) {
			continue
		}
		d.settle(current.File.String())
		if d.isFromModpack(current) && !d.keepsDropped(current) {
			leaving[string(current.Key)] = current
		}
	}
	for d.keepsNeeded(leaving, users) {
	}
	for _, key := range slices.Sorted(maps.Keys(leaving)) {
		current := leaving[key]
		d.add(Change{
			Name: current.Name, Path: current.File.String(), IsAddon: true, Fate: Removed,
			leaves: []string{current.File.String()}, forgets: current.Key,
		})
	}
	return nil
}

// isFromModpack also counts a file inside the modpack that the user recognized.
func (d *decision) isFromModpack(current addon.Installed) bool {
	_, wasThere := d.broughtAs(current)
	_, wasAddon := d.before.Addons[current.Key]
	switch current.Origin {
	case addon.FromModpack:
		return wasThere || !d.KnowsInstalled
	case addon.Chosen:
		return wasThere && !wasAddon
	}
	return false
}

func (d *decision) keepsDropped(current addon.Installed) bool {
	change := Change{Name: current.Name, Path: current.File.String(), IsAddon: true}
	switch {
	case current.State == addon.Missing:
		change.Fate, change.forgets = remembered, current.Key
	case current.IsPinned:
		change.Fate = KeptPinned
	case d.isOwn(current) && !d.replacesOwn:
		change.Fate = KeptOwn
	default:
		return false
	}
	d.add(change)
	return true
}

// keepsNeeded looks for one addon that something else still needs. What that one needs stays
// too, so it is repeated until nothing is found.
func (d *decision) keepsNeeded(leaving map[string]addon.Installed, users map[addon.Key][]string) bool {
	for _, key := range slices.Sorted(maps.Keys(leaving)) {
		current := leaving[key]
		isNeeded := slices.ContainsFunc(users[current.Key], func(user string) bool {
			_, leaves := leaving[user]
			return !leaves && !d.isReplacing(user)
		})
		if !isNeeded {
			continue
		}
		delete(leaving, key)
		change := Change{Name: current.Name, Path: current.File.String(), IsAddon: true, Fate: remembered, record: current.Record}
		change.record.Origin = addon.Needed
		d.add(change)
		return true
	}
	return false
}

// isReplacing receives the key of an addon, or the path of a file. The author of the modpack
// knows what the new files need.
func (d *decision) isReplacing(user string) bool {
	if hash, wasThere := d.before.Files[user]; wasThere && hash != d.after.Files[user] {
		return true
	}
	return slices.ContainsFunc(d.changes, func(change Change) bool {
		return change.Fate == Replaced && (string(change.record.Key) == user || string(change.forgets) == user)
	})
}

func (d *decision) files() error {
	var changes []Change
	for _, files := range []map[string]string{d.after.Files, d.before.Files} {
		for _, location := range slices.Sorted(maps.Keys(files)) {
			if d.isSettled(location) && !d.isOtherFile(location) {
				continue
			}
			change, err := d.file(location)
			if err != nil {
				return err
			}
			d.settle(location)
			if change.Fate != "" {
				changes = append(changes, change)
			}
		}
	}
	slices.SortFunc(changes, func(first, second Change) int { return strings.Compare(first.Path, second.Path) })
	d.changes = append(d.changes, changes...)
	return nil
}

// isOtherFile finds a name that differs from a decided one only in letter case, on a disk
// where both exist.
func (d *decision) isOtherFile(location string) bool {
	_, isWanted := d.after.Files[location]
	_, wasThere := d.before.Files[location]
	if isWanted || !wasThere {
		return false
	}
	twin, found := d.after.find(location, strings.EqualFold)
	return found && !d.isSamePath(twin, location)
}

func (d *decision) file(location string) (Change, error) {
	existing, err := d.at(location)
	if err != nil {
		return Change{}, err
	}
	previous := location
	if twin, found := d.before.find(location, d.isSamePath); found {
		previous = twin
	}
	change := Change{Name: location, Path: location, Fate: d.fateOf(location, previous, existing)}
	if change.Fate == Added || change.Fate == Replaced {
		change.hash = d.after.Files[location]
	}
	if change.Fate == Replaced || change.Fate == Removed {
		change.leaves = []string{previous}
	}
	return change, nil
}

// fateOf is empty for what does not change.
func (d *decision) fateOf(location, previous string, existing occupant) Fate {
	before, wasThere := d.before.Files[previous]
	after, stays := d.after.Files[location]
	isUntouched := (wasThere && existing.hash == before) || d.replacesOwn
	switch {
	case existing.isInTheWay:
		return KeptOwn
	case existing.hash == after || (wasThere && before == after):
		return ""
	case existing.isNothing() && wasThere && stays:
		return StaysOut
	case existing.isNothing():
		return Added
	case stays && isUntouched:
		return Replaced
	case isUntouched:
		return Removed
	}
	return KeptOwn
}

// occupant is what the instance has at a path.
type occupant struct {
	hash string
	// isInTheWay is for a folder where a file goes, or the reverse.
	isInTheWay bool
}

func (o occupant) isNothing() bool { return o.hash == "" && !o.isInTheWay }

func (d *decision) at(location string) (occupant, error) {
	for parent := path.Dir(location); parent != "."; parent = path.Dir(parent) {
		information, err := os.Stat(d.path(parent))
		if err == nil && !information.IsDir() {
			isLeaving, err := d.isLeavingFile(parent)
			return occupant{isInTheWay: !isLeaving}, err
		}
	}
	information, err := os.Stat(d.path(location))
	if errors.Is(err, fs.ErrNotExist) {
		return occupant{}, nil
	}
	if err != nil {
		return occupant{}, err
	}
	if !information.Mode().IsRegular() {
		return occupant{isInTheWay: true}, nil
	}
	hash, err := hashAt(d.path(location))
	return occupant{hash: hash}, err
}

func (d *decision) isLeavingFile(location string) (bool, error) {
	before, wasThere := d.before.Files[location]
	_, stays := d.after.Files[location]
	if !wasThere || stays {
		return false, nil
	}
	hash, err := hashAt(d.path(location))
	return hash == before || d.replacesOwn, err
}

// isSamePath ignores letter case only where the disk does.
func (u Update) isSamePath(first, second string) bool {
	if first == second || !strings.EqualFold(first, second) {
		return first == second
	}
	one, firstErr := os.Stat(u.path(first))
	other, secondErr := os.Stat(u.path(second))
	return firstErr == nil && secondErr == nil && os.SameFile(one, other)
}

func (u Update) path(relative string) string {
	return filepath.Join(u.manager.directory(u.Instance), filepath.FromSlash(relative))
}
