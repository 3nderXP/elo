package addon

import (
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

const configurationFolder = "config"

// configurationOf finds the settings of a mod, which its next version may write in another
// way. Mods name them after their identifier, such as config/sodium-options.json.
func configurationOf(record Record, directory string) ([]string, error) {
	if record.File.Type != Mod || !record.isPresent(directory) {
		return nil, nil
	}
	contents, _, err := readContents(record.File.in(directory))
	if err != nil {
		return nil, err
	}
	var found []string
	root := filepath.Join(directory, configurationFolder)
	err = filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		relative, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if first, _, _ := strings.Cut(relative, "/"); contents.IsNamed(first) {
			found = append(found, path.Join(configurationFolder, relative))
		}
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return found, err
}
