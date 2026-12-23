package storage

import (
	"os"
	"path/filepath"
)

// OverlapError reports two directories that must be apart and are not.
type OverlapError struct {
	Path  string
	Other string
}

func (e OverlapError) Error() string { return e.Path + " overlaps " + e.Other }

// Overlap tells whether one path is the other, or is inside it. It compares files
// instead of names, because links and letter case give one directory many names.
func Overlap(first, second string) bool {
	return contains(first, second) || contains(second, first)
}

func contains(directory, path string) bool {
	outer, err := os.Stat(directory)
	if err != nil {
		return false
	}
	for path = nearestExisting(path); ; path = filepath.Dir(path) {
		if inner, err := os.Stat(path); err == nil && os.SameFile(outer, inner) {
			return true
		}
		if path == filepath.Dir(path) {
			return false
		}
	}
}

func nearestExisting(path string) string {
	for {
		real, err := filepath.EvalSymlinks(path)
		if err == nil {
			return real
		}
		if path == filepath.Dir(path) {
			return path
		}
		path = filepath.Dir(path)
	}
}
