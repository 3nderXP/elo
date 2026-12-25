package link

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/3nderXP/elo/internal/instance"
)

type occupant int

const (
	nothing occupant = iota
	ownLink
	foreignLink
	realFiles
	// The game saves some files by replacing them, which turns a link into a file.
	rewrittenFile
)

// location is everything known about a managed path: what is on the disk and
// what the records say.
type location struct {
	path          Path
	place         string // in .minecraft
	backup        string
	occupant      occupant
	linkTarget    string
	hasBackup     bool
	blockedParent string
	instance      instance.Name
	original      Original
	// The disk shows a link or a backup that the records do not have. The Bash
	// version leaves this behind when it is interrupted.
	isUnrecorded bool
	// Each instance has its own, although the path is not a standard folder.
	isOwn bool
	// The mods of the active instance made it, and it is not linked yet.
	isNew bool
}

// isFree tells whether nothing of the user is in the way.
func (l location) isFree() bool {
	return l.occupant == nothing || l.occupant == ownLink
}

// withoutLink is the same place after unlinkSteps.
func (l location) withoutLink() location {
	if l.occupant == rewrittenFile || l.isNew {
		l.occupant, l.isNew = nothing, false
	}
	return l
}

func (w workspace) inspect(path Path) (location, error) {
	name, err := w.records.instanceAt(path)
	if err != nil {
		return location{}, err
	}
	at := location{
		path:     path,
		place:    w.place(path),
		backup:   w.backup(path),
		instance: name,
		original: w.records.originalAt(path),
		isOwn:    w.ownerships.Of(string(path)) == instance.Own,
	}
	if at.blockedParent, err = w.blockedParent(path); err != nil {
		return location{}, err
	}
	if at.hasBackup, err = exists(at.backup); err != nil {
		return location{}, err
	}
	if at.original == "" && at.hasBackup {
		at.original, at.isUnrecorded = BackedUp, true
	}
	if at.blockedParent != "" {
		return at, nil
	}
	if at, err = w.inspectPlace(at); err != nil {
		return location{}, err
	}
	at.isNew, err = w.isNew(at)
	return at, err
}

func (w workspace) inspectPlace(at location) (location, error) {
	target, isLink, err := w.files.LinkTarget(at.place)
	if err != nil {
		return location{}, err
	}
	if isLink {
		return w.inspectLink(at, target), nil
	}
	info, err := os.Lstat(at.place)
	if errors.Is(err, fs.ErrNotExist) {
		return at, nil
	}
	if err != nil {
		return location{}, err
	}
	at.occupant = realFiles
	if info.Mode().IsRegular() && w.linksFile(at) {
		at.occupant = rewrittenFile
	}
	return at, nil
}

// linksFile tells whether the instance that the path was linked to has a file there, or
// nothing, because collecting a rewritten file was interrupted.
func (w workspace) linksFile(at location) bool {
	if at.instance == "" {
		return false
	}
	info, err := os.Lstat(w.source(at.instance, at.path))
	return errors.Is(err, fs.ErrNotExist) || err == nil && info.Mode().IsRegular()
}

func (w workspace) inspectLink(at location, target string) location {
	at.occupant, at.linkTarget = foreignLink, target
	linked := w.linkedInstance(at.path, target)
	if linked == "" || at.instance != "" && at.instance != linked {
		return at
	}
	at.isUnrecorded = at.isUnrecorded || at.instance == ""
	at.occupant, at.instance = ownLink, linked
	return at
}

// linkedInstance returns the instance whose copy of the path is the target.
func (w workspace) linkedInstance(path Path, target string) instance.Name {
	relative, err := filepath.Rel(w.home.InstancesDirectory(), target)
	if err != nil {
		return ""
	}
	first, _, _ := strings.Cut(filepath.ToSlash(relative), "/")
	name, err := instance.ParseName(first)
	if err != nil || filepath.Clean(target) != w.source(name, path) {
		return ""
	}
	return name
}

// blockedParent returns the first parent that is not a real directory. Following
// it would change files outside .minecraft.
func (w workspace) blockedParent(path Path) (string, error) {
	parent := w.minecraft
	parts := strings.Split(string(path), "/")
	for _, part := range parts[:len(parts)-1] {
		parent = filepath.Join(parent, part)
		info, err := os.Lstat(parent)
		if errors.Is(err, fs.ErrNotExist) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		if !info.IsDir() {
			return parent, nil
		}
	}
	return "", nil
}

// backedUpPaths finds every backup, recorded or not.
func (w workspace) backedUpPaths() ([]Path, error) {
	directory := w.home.BackupsDirectory()
	var paths []Path
	err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(directory, path)
		if err != nil {
			return err
		}
		original, isBackup := strings.CutSuffix(filepath.ToSlash(relative), backupSuffix)
		if parsed, err := ParsePath(original); isBackup && err == nil && !isTemporary(entry.Name()) {
			paths = append(paths, parsed)
		}
		if entry.IsDir() && (isBackup || isTemporary(entry.Name())) {
			return fs.SkipDir
		}
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return paths, err
}

func isTemporary(name string) bool {
	return strings.HasPrefix(name, TemporaryPrefix)
}

func exists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
