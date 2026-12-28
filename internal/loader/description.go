package loader

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/storage"
)

// description is the file of a version, which has its name and is inside of a folder with it too.
type description struct {
	id      string
	target  instance.Target
	content []byte
}

// safeID has nothing that could lead to another folder, because it comes from the internet.
var safeID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]*$`)

func newDescription(content []byte, target instance.Target) (description, error) {
	var file versionFile
	err := json.Unmarshal(content, &file)
	isForTarget := file.Extends == string(target.Version) && file.releaseOf(target.Loader) != ""
	if err != nil || !safeID.MatchString(file.ID) || file.MainClass == "" || !isForTarget {
		return description{}, InvalidDescriptionError{Loader: target.Loader}
	}
	return description{id: file.ID, target: target, content: content}, nil
}

// writeIn never replaces a file. Another program may have installed the same version meanwhile.
func (d description) writeIn(minecraft string) error {
	path := pathOf(minecraft, d.id)
	if Read(minecraft, d.id).Target == d.target {
		return nil
	}
	if _, err := os.Lstat(path); err == nil {
		return OccupiedError{Path: path}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return writeWithMode(path, d.content, 0o644)
}

// writeWithMode exists because storage makes files that only the user can read.
func writeWithMode(path string, content []byte, mode os.FileMode) error {
	if err := storage.WriteFile(path, content); err != nil {
		return err
	}
	return os.Chmod(path, mode)
}
