package platform

import (
	"crypto/rand"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/3nderXP/elo/internal/link"
)

const (
	copyPrefix  = link.TemporaryPrefix + "copy-"
	asidePrefix = link.TemporaryPrefix + "moved-"
	trashPrefix = link.TemporaryPrefix + "trash-"
)

// Move never overwrites. It also works between disks.
func (Files) Move(source, destination string) error {
	err := rename(source, destination)
	if errors.Is(err, errOtherDisk) {
		return moveByCopying(source, destination)
	}
	return err
}

func rename(source, destination string) error {
	found, err := exists(destination)
	if err != nil {
		return err
	}
	if found {
		return &fs.PathError{Op: "move", Path: destination, Err: fs.ErrExist}
	}
	return explainUse(source, os.Rename(source, destination))
}

// moveByCopying never shows half of the files at either place:
//
//  1. copy to a temporary name beside the destination
//  2. set the source aside, if it did not change during the copy
//  3. give the copy its final name
//  4. delete what was set aside
//
// While the copy has its temporary name, the source is the one that counts.
// SettleMove depends on this order.
func moveByCopying(source, destination string) error {
	copied, aside := beside(destination, copyPrefix), beside(source, asidePrefix)
	before, err := takeFingerprints(source)
	if err != nil {
		return err
	}
	if err := makeCopy(source, copied); err != nil {
		return errors.Join(err, os.RemoveAll(copied))
	}
	if err := setAside(source, aside, before); err != nil {
		return errors.Join(err, os.RemoveAll(copied))
	}
	if err := publish(copied, destination); err != nil {
		return errors.Join(err, rename(aside, source), os.RemoveAll(copied))
	}
	return discard(aside)
}

// Copy gives the copy its name only when it is complete. It never overwrites, and copies
// what a link leads to.
func (Files) Copy(source, destination string) error {
	real, err := filepath.EvalSymlinks(source)
	if err != nil {
		return err
	}
	copied := beside(destination, copyPrefix)
	if err := makeCopy(real, copied); err != nil {
		return errors.Join(err, os.RemoveAll(copied))
	}
	if err := publish(copied, destination); err != nil {
		return errors.Join(err, os.RemoveAll(copied))
	}
	return nil
}

// SettleMove finishes or undoes a move between disks that was interrupted, and
// deletes what it left behind.
func (Files) SettleMove(source, destination string) error {
	emptyTrash(filepath.Dir(source))
	copied, aside := beside(destination, copyPrefix), beside(source, asidePrefix)
	isAside, err := exists(aside)
	if err != nil {
		return err
	}
	if !isAside {
		return os.RemoveAll(copied)
	}
	isCopied, err := exists(copied)
	if err != nil {
		return err
	}
	arrived, err := exists(destination)
	if err != nil {
		return err
	}
	// Something at the destination beside an unfinished copy is not the copy: the
	// game may have made it.
	if arrived && !isCopied {
		return discard(aside)
	}
	if err := rename(aside, source); errors.Is(err, fs.ErrExist) {
		return link.InterruptedMoveError{Path: source, Aside: aside}
	} else if err != nil {
		return err
	}
	return os.RemoveAll(copied)
}

// SyncDirectory makes sure that new names in a directory are on the disk.
func (Files) SyncDirectory(path string) error { return syncDirectory(path) }

func makeCopy(source, copied string) error {
	// Left by an interrupted move.
	if err := os.RemoveAll(copied); err != nil {
		return err
	}
	if err := copyTree(source, copied); err != nil {
		return err
	}
	return errors.Join(syncTree(copied), syncDirectory(filepath.Dir(copied)))
}

// setAside checks twice, because a game that is open may write during the copy.
// Once the source has another name, new files of the game do not reach it.
func setAside(source, aside string, before map[string]fingerprint) error {
	if err := requireUnchanged(source, before, source); err != nil {
		return err
	}
	if err := rename(source, aside); err != nil {
		return err
	}
	if err := errors.Join(requireUnchanged(aside, before, source), syncDirectory(filepath.Dir(source))); err != nil {
		return errors.Join(err, rename(aside, source))
	}
	return nil
}

func requireUnchanged(path string, before map[string]fingerprint, source string) error {
	now, err := takeFingerprints(path)
	if err != nil {
		return err
	}
	if !maps.Equal(before, now) {
		return link.ChangedError{Path: source}
	}
	return nil
}

func publish(copied, destination string) error {
	if err := rename(copied, destination); err != nil {
		return err
	}
	if err := syncDirectory(filepath.Dir(destination)); err != nil {
		return errors.Join(err, rename(destination, copied))
	}
	return nil
}

// discard renames before deleting. A deletion can stop halfway, and SettleMove
// must never take what is left of it for the files of the user.
func discard(aside string) error {
	if err := os.Rename(aside, newTrash(filepath.Dir(aside))); err != nil {
		return err
	}
	emptyTrash(filepath.Dir(aside))
	return nil
}

func newTrash(directory string) string {
	return filepath.Join(directory, trashPrefix+rand.Text())
}

// emptyTrash ignores errors: what cannot be deleted is only wasted space.
func emptyTrash(directory string) {
	entries, _ := os.ReadDir(directory)
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), trashPrefix) {
			_ = os.RemoveAll(filepath.Join(directory, entry.Name()))
		}
	}
}

func beside(path, prefix string) string {
	return filepath.Join(filepath.Dir(path), prefix+filepath.Base(path))
}

func exists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
