package storage

import (
	"errors"
	"io/fs"
	"os"
)

// Snapshot remembers a .conf file. restore puts it back, or deletes it when there was
// none.
func Snapshot(path string) (restore func() error, err error) {
	document, err := ReadDocument(path)
	if errors.Is(err, fs.ErrNotExist) {
		return func() error { return removeIfExists(path) }, nil
	}
	return func() error { return document.Write(path) }, err
}

func removeIfExists(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
