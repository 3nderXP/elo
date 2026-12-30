// Package platform holds what differs between operating systems.
package platform

import (
	"errors"
	"io/fs"
	"os"

	"github.com/3nderXP/elo/internal/link"
)

// Files links, moves, deletes, and locks files and directories.
type Files struct{}

func (Files) Link(target, path string) error {
	return os.Symlink(target, path)
}

// CheckLinks makes a link and removes it. Some disks do not support links, and
// Windows allows them only to some users.
func (f Files) CheckLinks(directory string) error {
	path := newTrash(directory)
	err := f.Link(directory, path)
	if isForbidden(err) {
		return link.LinksForbiddenError{Directory: directory}
	}
	if err != nil {
		return link.LinksUnsupportedError{Directory: directory, Cause: err}
	}
	return f.Unlink(path)
}

func (Files) LinkTarget(path string) (target string, isLink bool, err error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil || info.Mode()&fs.ModeSymlink == 0 {
		return "", false, err
	}
	target, err = os.Readlink(path)
	return target, true, err
}

// Unlink removes a link, and refuses anything else.
func (f Files) Unlink(path string) error {
	_, isLink, err := f.LinkTarget(path)
	if err != nil {
		return err
	}
	if !isLink {
		return &fs.PathError{Op: "unlink", Path: path, Err: fs.ErrInvalid}
	}
	return os.Remove(path)
}

func (Files) Delete(path string) error {
	return explainUse(path, os.RemoveAll(path))
}

func explainUse(path string, err error) error {
	if isInUse(err) {
		return link.InUseError{Path: path}
	}
	return err
}
