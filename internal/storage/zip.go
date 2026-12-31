package storage

import (
	"archive/zip"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

type FileExistsError struct{ Path string }

func (e FileExistsError) Error() string { return "file already exists: " + e.Path }

type FileNotFoundError struct{ Path string }

func (e FileNotFoundError) Error() string { return "file not found: " + e.Path }

type FolderMissingError struct{ Path string }

func (e FolderMissingError) Error() string { return "folder does not exist: " + e.Path }

// CheckNewFile tells whether a file can be created without overwriting anything.
func CheckNewFile(path string) error {
	folder := filepath.Dir(path)
	if info, err := os.Stat(folder); err != nil || !info.IsDir() {
		return FolderMissingError{Path: folder}
	}
	_, err := os.Lstat(path)
	if err == nil {
		return FileExistsError{Path: path}
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// WriteZip gives the file its name only when it is complete. move must never overwrite.
func WriteZip(path string, move func(source, destination string) error, fill func(*zip.Writer) error) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".elo-export-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	archive := zip.NewWriter(file)
	err = fill(archive)
	if err == nil {
		err = archive.Close()
	}
	if err := errors.Join(err, file.Sync(), file.Close()); err != nil {
		return err
	}
	// Temporary files are private, and this one may be shared.
	if err := os.Chmod(file.Name(), 0o644); err != nil {
		return err
	}
	return move(file.Name(), path)
}
