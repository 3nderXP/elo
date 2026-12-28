package loader

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"github.com/3nderXP/elo/internal/instance"
)

const librariesFolder = "libraries"

// prepared is a version that is complete, in a folder of Elo, before the one of the game changes.
type prepared struct {
	folder  string
	version Version
}

func (m Manager) prepare(ctx context.Context, planned Installation, report func(Stage)) (ready prepared, err error) {
	report(Downloading)
	release, err := m.releaseFor(ctx, planned)
	if err != nil {
		return ready, err
	}
	if err := os.MkdirAll(m.home.CacheDirectory(), 0o700); err != nil {
		return ready, err
	}
	if ready.folder, err = os.MkdirTemp(m.home.CacheDirectory(), "loader-*"); err != nil {
		return ready, err
	}
	wanted := Wanted{Target: planned.Target, Release: release}
	if err := m.publishers[planned.Target.Loader].Prepare(ctx, wanted, ready.folder, report); err != nil {
		return ready, err
	}
	ready.version = newestFor(Installed(ready.folder), planned.Target, release)
	if ready.version.Release == "" {
		return ready, InvalidDescriptionError{Loader: planned.Target.Loader}
	}
	return ready, nil
}

func (p prepared) discard() {
	if p.folder != "" {
		_ = os.RemoveAll(p.folder)
	}
}

// moveTo never replaces a file. Another program may have installed the same version meanwhile. The
// description goes last, because a launcher shows the version as soon as it is there.
func (p prepared) moveTo(minecraft string, files Files) error {
	description := pathOf(minecraft, p.version.ID)
	if Read(minecraft, p.version.ID).Target == p.version.Target {
		return nil
	}
	if _, err := os.Lstat(description); err == nil {
		return OccupiedError{Path: description}
	}
	paths, err := p.files()
	if err != nil {
		return err
	}
	for _, path := range append(paths, pathOf("", p.version.ID)) {
		if err := moveMissing(files, filepath.Join(p.folder, path), filepath.Join(minecraft, path)); err != nil {
			return err
		}
	}
	return nil
}

func moveMissing(files Files, source, destination string) error {
	if _, err := os.Lstat(destination); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	return files.Move(source, destination)
}

// files are relative to the folder. The description of the version is not among them.
func (p prepared) files() ([]string, error) {
	var found []string
	for _, folder := range []string{librariesFolder, versionsFolder} {
		err := filepath.WalkDir(filepath.Join(p.folder, folder), func(path string, entry fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil || !entry.Type().IsRegular() || path == pathOf(p.folder, p.version.ID) {
				return err
			}
			relative, err := filepath.Rel(p.folder, path)
			found = append(found, relative)
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return found, nil
}

// safeID has nothing that could lead to another folder, because it comes from the internet.
var safeID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]*$`)

// WriteVersion is for the publishers that send the description of a version.
func WriteVersion(folder string, loader instance.Loader, content []byte) error {
	var file versionFile
	err := json.Unmarshal(content, &file)
	if err != nil || !safeID.MatchString(file.ID) || file.MainClass == "" {
		return InvalidDescriptionError{Loader: loader}
	}
	path := pathOf(folder, file.ID)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o644)
}
