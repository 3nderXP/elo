package history

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/3nderXP/elo/internal/storage"
)

// Restorer decides what a document says after an undo, from how it was before and after the
// change, and how it is now.
type Restorer func(before, after, current storage.Document) (storage.Document, error)

// Undo can be repeated after an interruption. Documents without a restorer go back line by
// line. The caller must have the lock.
func (k Keeper) Undo(point Point, restorers map[string]Restorer) error {
	steps := []func(Point) error{
		func(point Point) error { return point.write(false) },
		k.settle,
		Point.takeBackEdits,
		k.takeBackNames,
		k.withdrawPlaced,
		k.bringBackRemoved,
		k.bringBackCopies,
		func(point Point) error { return point.restoreDocuments(restorers) },
		Point.forget,
	}
	for _, step := range steps {
		if err := step(point); err != nil {
			return err
		}
	}
	return nil
}

// settle finishes the moves between disks that stopped halfway, in both directions.
func (k Keeper) settle(point Point) error {
	type move struct{ source, destination string }
	var moves []move
	for _, removed := range point.record.Removed {
		inInstance, kept := point.inInstance(removed), point.in(filesFolder, removed)
		moves = append(moves, move{inInstance, kept}, move{kept, inInstance})
	}
	// The prepared files are gone, so only what is beside their destinations matters.
	prepared := filepath.Join(point.path, "prepared")
	for _, placed := range point.record.Placed {
		moves = append(moves, move{prepared, point.inInstance(placed.Path)})
	}
	for _, move := range moves {
		if !hasFolder(move.source) || !hasFolder(move.destination) {
			continue
		}
		if err := k.files.SettleMove(move.source, move.destination); err != nil {
			return err
		}
	}
	return nil
}

// hasFolder is false when a file is back where a change had made a folder.
func hasFolder(path string) bool {
	information, err := os.Stat(filepath.Dir(path))
	return err == nil && information.IsDir()
}

// isUntouched tells that the file at a path is the one from before the change, which never
// left or is already back. Some disks ignore letter case.
func (p Point) isUntouched(path string) bool {
	return slices.ContainsFunc(p.record.Removed, func(removed string) bool {
		if !strings.EqualFold(removed, path) {
			return false
		}
		_, err := os.Lstat(p.in(filesFolder, removed))
		return errors.Is(err, fs.ErrNotExist)
	})
}

func (k Keeper) withdrawPlaced(point Point) error {
	for _, placed := range point.record.Placed {
		if point.isUntouched(placed.Path) || !hasFolder(point.inInstance(placed.Path)) {
			continue
		}
		if err := k.withdraw(point.inInstance(placed.Path), placed.SHA512); err != nil {
			return err
		}
		removeEmptyParents(point.directory, placed.Path)
	}
	return nil
}

func (k Keeper) bringBackRemoved(point Point) error {
	for _, removed := range point.record.Removed {
		if err := k.bringBack(point.in(filesFolder, removed), point.inInstance(removed)); err != nil {
			return err
		}
	}
	return nil
}

func (k Keeper) bringBackCopies(point Point) error {
	for _, copied := range point.record.Copied {
		differs, err := point.differs(copied)
		if err != nil {
			return err
		}
		if !differs {
			continue
		}
		if err := k.bringBack(point.in(copiesFolder, copied), point.inInstance(copied)); err != nil {
			return err
		}
	}
	return nil
}

// withdraw deletes a file that can be downloaded again, and keeps one that changed.
func (k Keeper) withdraw(path, expected string) error {
	hash, exists, err := hashOf(path)
	if err != nil || !exists {
		return err
	}
	if hash != expected {
		return k.setAside(path)
	}
	return os.Remove(path)
}

func (k Keeper) bringBack(kept, destination string) error {
	if _, err := os.Lstat(kept); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err := k.setAside(destination); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	return k.files.Move(kept, destination)
}

// setAside gives a file the name that Elo also uses for what the game replaces.
func (k Keeper) setAside(path string) error {
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	free := path + ".previous"
	for number := 2; ; number++ {
		if _, err := os.Lstat(free); errors.Is(err, fs.ErrNotExist) {
			return k.files.Move(path, free)
		}
		free = path + ".previous-" + strconv.Itoa(number)
	}
}

// removeEmptyParents keeps the first folder, which may be one that every instance has, and
// links to other folders.
func removeEmptyParents(directory, path string) {
	parent := filepath.Dir(filepath.FromSlash(path))
	for filepath.Dir(parent) != "." {
		location := filepath.Join(directory, parent)
		information, err := os.Lstat(location)
		if err != nil || !information.IsDir() || os.Remove(location) != nil {
			return
		}
		parent = filepath.Dir(parent)
	}
}

// restoreDocuments keeps what other commands wrote after the change.
func (p Point) restoreDocuments(restorers map[string]Restorer) error {
	for _, kept := range p.record.Documents {
		before, beforeErr := storage.ReadDocument(p.in(beforeFolder, kept.Name))
		after, afterErr := storage.ReadDocument(p.in(afterFolder, kept.Name))
		current, err := storage.ReadDocument(p.inInstance(kept.Name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err := errors.Join(beforeErr, afterErr, err); err != nil {
			return err
		}
		restore, isKnown := restorers[kept.Name]
		if !isKnown {
			restore = byLine(kept.Lists)
		}
		restored, err := restore(before, after, current)
		if err != nil {
			return err
		}
		if err := restored.Write(p.inInstance(kept.Name)); err != nil {
			return err
		}
	}
	return nil
}

func byLine(lists []string) Restorer {
	return func(before, after, current storage.Document) (storage.Document, error) {
		err := current.Revert(before, after, lists)
		return current, err
	}
}
