package icon

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// prune deletes the oldest icons when the cache is too large.
func (c Cache) prune() error {
	entries, err := os.ReadDir(c.home.IconsDirectory())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var icons []fs.FileInfo
	total := int64(0)
	for _, entry := range entries {
		// Another Elo may have deleted it in the meantime.
		if description, err := entry.Info(); err == nil {
			icons = append(icons, description)
			total += description.Size()
		}
	}
	slices.SortFunc(icons, func(a, b fs.FileInfo) int { return a.ModTime().Compare(b.ModTime()) })
	for _, oldest := range icons {
		if total <= largestCache {
			return nil
		}
		if err := os.Remove(filepath.Join(c.home.IconsDirectory(), oldest.Name())); err != nil {
			return err
		}
		total -= oldest.Size()
	}
	return nil
}
