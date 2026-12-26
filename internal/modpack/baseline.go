package modpack

import (
	"archive/zip"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/storage"
)

// baselineFile is inside the instance. Copies for other people do not have it.
const baselineFile = instance.BroughtFile

// baseline remembers what a version of a modpack brought. Whatever is different now was
// changed by the user or by the game.
type baseline struct {
	Modpack string `json:"modpack"`
	Version string `json:"version"`
	// Files has the SHA-512 of each file, by its path.
	Files map[string]string `json:"files"`
	// Addons has the paths of the files that are addons.
	Addons map[addon.Key]string `json:"addons"`
}

// find prefers the exact path.
func (b baseline) find(location string, isSame func(first, second string) bool) (string, bool) {
	if _, found := b.Files[location]; found {
		return location, true
	}
	for candidate := range b.Files {
		if strings.EqualFold(candidate, location) && isSame(candidate, location) {
			return candidate, true
		}
	}
	return "", false
}

// baseline leaves out what an update never touches.
func (p Pack) baseline() (baseline, error) {
	brought := baseline{Modpack: p.Name, Version: p.Version, Addons: map[addon.Key]string{}, Files: map[string]string{}}
	for _, record := range p.records() {
		brought.Addons[record.Key] = record.File.String()
	}
	for _, packed := range p.Files {
		if !belongsToThePlayer(packed.Path) {
			brought.Files[packed.Path] = packed.sha512
		}
	}
	return brought, p.hashOverrides(brought.Files)
}

func (p Pack) hashOverrides(hashes map[string]string) error {
	if len(p.overrides) == 0 {
		return nil
	}
	archive, err := zip.OpenReader(p.path)
	if err != nil {
		return InvalidArchiveError{Path: p.path}
	}
	defer archive.Close()
	for _, override := range p.overrides {
		if belongsToThePlayer(override.path) {
			continue
		}
		content, err := archive.Open(override.entry)
		if err != nil {
			return err
		}
		hashes[override.path], err = hashOf(content)
		if err != nil {
			return err
		}
	}
	return nil
}

// belongsToThePlayer finds the worlds and the choices of the player. A modpack may start
// them, but never changes them.
func belongsToThePlayer(path string) bool {
	return instance.IsGameFile(path) || strings.EqualFold(rootOf(path), "saves")
}

func hashOf(content io.ReadCloser) (string, error) {
	defer content.Close()
	hash := sha512.New()
	_, err := io.Copy(hash, content)
	return hex.EncodeToString(hash.Sum(nil)), err
}

// hashAt is empty when there is no file. Anything else that is there is an error.
func hashAt(path string) (string, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", InUseError{Path: path}
	}
	content, err := os.Open(path)
	if err != nil {
		return "", err
	}
	return hashOf(content)
}

func (b baseline) write(directory string) error {
	content, err := json.Marshal(b)
	if err != nil {
		return err
	}
	return storage.WriteFile(filepath.Join(directory, baselineFile), content)
}

// readBaseline finds nothing when the file is about another modpack or version, or when
// it was damaged. The provider is asked then.
func readBaseline(directory string, installed instance.Imported) (baseline, bool) {
	content, err := os.ReadFile(filepath.Join(directory, baselineFile))
	if err != nil {
		return baseline{}, false
	}
	var brought baseline
	if err := json.Unmarshal(content, &brought); err != nil {
		return baseline{}, false
	}
	return brought, brought.Modpack == installed.Modpack && brought.Version == installed.Version
}
