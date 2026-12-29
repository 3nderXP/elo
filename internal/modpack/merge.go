package modpack

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
)

// merge is how a modpack comes to an instance that already has something. What is there stays,
// because the user chose it, and everything else comes.
type merge struct {
	// skipped has the paths of the modpack that do not come, in lower case.
	skipped map[string]bool
	// kept names what stays although the modpack has something else.
	kept []string
	// records are the addons that Elo manages from now on.
	records []addon.Record
}

func (m merge) skips(path string) bool { return m.skipped[strings.ToLower(path)] }

func (m *merge) skip(path string) { m.skipped[strings.ToLower(path)] = true }

func (m *merge) keep(name, path string) {
	m.skip(path)
	m.kept = appendMissing(m.kept, name)
}

// merging works out a merge. It only reads, so it can be repeated right before the change.
type merging struct {
	merge
	directory string
	installed []addon.Installed
}

func (i Installation) merge() (merge, error) {
	installed, err := i.manager.addons.List(i.Name)
	if err != nil {
		return merge{}, err
	}
	m := merging{merge: merge{skipped: map[string]bool{}}, directory: i.manager.directory(i.Name), installed: installed}
	isAddon := map[string]bool{}
	for _, record := range i.Pack.records() {
		isAddon[record.File.String()] = true
		if err := m.addAddon(record); err != nil {
			return merge{}, err
		}
	}
	brought, err := i.Pack.baseline()
	if err != nil {
		return merge{}, err
	}
	for _, path := range i.Pack.paths() {
		if isAddon[path] || instance.IsGameFile(path) {
			continue
		}
		if err := m.addFile(path, brought.Files[path]); err != nil {
			return merge{}, err
		}
	}
	return m.merge, nil
}

func (m *merging) addAddon(record addon.Record) error {
	path := record.File.String()
	if current, isManaged := m.managed(record.Key); isManaged {
		if current.State != addon.Missing || current.IsPinned {
			m.stay(current, record)
			return nil
		}
		record = inheriting(record, current)
	}
	existing, err := m.at(path)
	if err != nil {
		return err
	}
	if existing.isNothing() {
		return m.addUnlessByHand(record)
	}
	if existing.hash != record.SHA512 {
		m.keep(record.Name, path)
		return nil
	}
	m.recognize(record, record.File)
	return nil
}

func (m *merging) managed(key addon.Key) (addon.Installed, bool) {
	at := slices.IndexFunc(m.installed, func(current addon.Installed) bool {
		return current.State != addon.External && current.Key == key
	})
	if at < 0 {
		return addon.Installed{}, false
	}
	return m.installed[at], true
}

// stay leaves out the addon of the modpack, because the game does not accept the same mod twice.
func (m *merging) stay(current addon.Installed, record addon.Record) {
	if current.State == addon.Managed && current.SHA512 == record.SHA512 {
		m.skip(record.File.String())
		return
	}
	m.keep(current.Name, record.File.String())
}

// addUnlessByHand does not bring a file that the user has with another name.
func (m *merging) addUnlessByHand(record addon.Record) error {
	for _, other := range m.installed {
		if other.State != addon.External || other.File.Type != record.File.Type {
			continue
		}
		hash, err := hashAt(filepath.Join(m.directory, filepath.FromSlash(other.File.String())))
		if err != nil {
			return err
		}
		if hash == record.SHA512 {
			m.recognize(record, other.File)
			return nil
		}
	}
	m.records = append(m.records, record)
	return nil
}

// recognize manages a file that is already there, unless Elo knows it as something else.
func (m *merging) recognize(record addon.Record, file addon.File) {
	m.skip(record.File.String())
	isKnown := slices.ContainsFunc(m.installed, func(current addon.Installed) bool {
		return current.State != addon.External && current.File == file
	})
	if isKnown {
		return
	}
	record.File, record.Origin = file, addon.Chosen
	m.records = append(m.records, record)
}

func (m *merging) addFile(path, hash string) error {
	if world := worldOf(path); world != "" {
		return m.addToWorld(world, path)
	}
	existing, err := m.at(path)
	switch {
	case err != nil:
		return err
	case existing.isNothing():
	case existing.hash != "" && existing.hash == hash:
		m.skip(path)
	default:
		m.keep(path, path)
	}
	return nil
}

// addToWorld never mixes two worlds with the same name.
func (m *merging) addToWorld(world, path string) error {
	existing, err := m.at(world)
	if err == nil && !existing.isNothing() {
		m.keep(world, path)
	}
	return err
}

// worldOf is empty for what is not in a world.
func worldOf(location string) string {
	parts := strings.SplitN(location, "/", 3)
	if len(parts) < 3 || !strings.EqualFold(parts[0], "saves") {
		return ""
	}
	return path.Join(parts[0], parts[1])
}

func (m *merging) at(path string) (occupant, error) {
	location := filepath.Join(m.directory, filepath.FromSlash(path))
	information, err := os.Lstat(location)
	if isMissing(err) {
		isBlocked, err := m.isBlocked(path)
		return occupant{isInTheWay: isBlocked}, err
	}
	if err != nil {
		return occupant{}, err
	}
	if !information.Mode().IsRegular() {
		return occupant{isInTheWay: true}, nil
	}
	hash, err := hashAt(location)
	return occupant{hash: hash}, err
}

// isBlocked is true when a file is where the modpack needs a folder. Windows only says that the
// path does not exist, so the folders above it have the answer.
func (m *merging) isBlocked(location string) (bool, error) {
	for folder := path.Dir(location); folder != "."; folder = path.Dir(folder) {
		information, err := os.Stat(filepath.Join(m.directory, filepath.FromSlash(folder)))
		if isMissing(err) {
			continue
		}
		return err == nil && !information.IsDir(), err
	}
	return false, nil
}

func isMissing(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}
