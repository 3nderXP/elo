package platform

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"

	"github.com/3nderXP/elo/internal/link"
)

const (
	// deepestOpenFile reaches saves/<world>/session.lock, which the game keeps open while somebody
	// plays, without reading every piece of every world.
	deepestOpenFile = 2

	// An antivirus or a search index opens a file for a moment.
	triesToOpen      = 5
	timeBetweenTries = 200 * time.Millisecond
)

// CheckUnused follows links, because the game opens the files of the instance through them.
func (Files) CheckUnused(path string) error {
	real, err := filepath.EvalSymlinks(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return filepath.WalkDir(real, func(found string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && depth(real, found) >= deepestOpenFile {
			return filepath.SkipDir
		}
		if entry.Type().IsRegular() && isHeld(found) {
			return link.InUseError{Path: found}
		}
		return nil
	})
}

func depth(root, path string) int {
	if root == path {
		return 0
	}
	return 1 + strings.Count(strings.TrimPrefix(path, root+string(filepath.Separator)), string(filepath.Separator))
}

func isHeld(path string) bool {
	for range triesToOpen {
		if !isInUse(openAlone(path)) {
			return false
		}
		time.Sleep(timeBetweenTries)
	}
	return true
}

// openAlone shares the file with nobody, so it fails while any other program has it open.
func openAlone(path string) error {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	const alone = 0
	handle, err := windows.CreateFile(name, windows.DELETE, alone, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	return windows.CloseHandle(handle)
}
