package platform

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func copyTree(source, destination string) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		return copyEntry(path, filepath.Join(destination, relative), entry)
	})
}

func copyEntry(source, destination string, entry fs.DirEntry) error {
	info, err := entry.Info()
	if err != nil {
		return err
	}
	switch info.Mode().Type() {
	case fs.ModeDir:
		// The owner must be able to write, or the content could not be copied.
		return os.Mkdir(destination, info.Mode().Perm()|0o700)
	case fs.ModeSymlink:
		return copyLink(source, destination)
	case 0:
		return copyFile(source, destination, info)
	}
	return &fs.PathError{Op: "copy", Path: source, Err: errors.ErrUnsupported}
}

func copyLink(source, destination string) error {
	target, err := os.Readlink(source)
	if err != nil {
		return err
	}
	return os.Symlink(target, destination)
}

func copyFile(source, destination string, info fs.FileInfo) error {
	from, err := os.Open(source)
	if err != nil {
		return err
	}
	defer from.Close()

	to, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(to, from)
	// The original is deleted next, so the copy must really be on the disk.
	if err := errors.Join(copyErr, to.Sync(), to.Close()); err != nil {
		return err
	}
	return os.Chtimes(destination, info.ModTime(), info.ModTime())
}

// syncTree makes sure the names inside every directory are on the disk. The
// content of the files already is.
func syncTree(root string) error {
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return err
		}
		return syncDirectory(path)
	})
}

type fingerprint struct {
	size    int64
	changed int64
	mode    fs.FileMode
}

// takeFingerprints describes every file of a tree well enough to notice changes.
func takeFingerprints(root string) (map[string]fingerprint, error) {
	found := map[string]fingerprint{}
	err := filepath.WalkDir(root, func(path string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// On Windows, what the directory says about an open file may be old.
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		found[relative] = fingerprint{size: info.Size(), changed: info.ModTime().UnixNano(), mode: info.Mode()}
		return err
	})
	return found, err
}
