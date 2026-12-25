package link

import (
	"errors"
	"io/fs"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/storage"
)

const (
	originalKeyPrefix = "ORIGINAL_"
	keyMinecraftPath  = "MINECRAFT_PATH"
	keyMissingFor     = "MISSING_FOR"
	keyMissingPaths   = "MISSING_PATHS"
)

// Original is what was at a path before Elo linked it.
type Original string

const (
	BackedUp Original = "backed_up"
	Absent   Original = "absent"
	Removed  Original = "removed"
)

// records remember what Elo did to each path. Every change is saved at once, so
// an interruption loses at most the last step.
type records struct {
	file      string
	minecraft string
	document  storage.Document
}

func readRecords(home storage.Home, minecraft string) (*records, error) {
	document, err := storage.ReadDocument(home.StateFile())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return &records{file: home.StateFile(), minecraft: minecraft, document: document}, nil
}

// madeFor returns the Minecraft directory that the records describe, or nothing
// when the Bash version, which does not write it, made them.
func (r *records) madeFor() string {
	return r.document.Value(keyMinecraftPath)
}

func (r *records) instances() []string {
	var names []string
	for _, key := range r.document.Keys() {
		if strings.HasPrefix(key, storage.LinkedKeyPrefix) {
			names = append(names, r.document.Value(key))
		}
	}
	return names
}

func (r *records) paths() []string {
	var paths []string
	for _, key := range r.document.Keys() {
		for _, prefix := range []string{storage.LinkedKeyPrefix, originalKeyPrefix} {
			if path, found := strings.CutPrefix(key, prefix); found {
				paths = append(paths, path)
			}
		}
	}
	return paths
}

func (r *records) instanceAt(path Path) (instance.Name, error) {
	name := r.document.Value(storage.LinkedKeyPrefix + string(path))
	if name == "" {
		return "", nil
	}
	return instance.ParseName(name)
}

func (r *records) originalAt(path Path) Original {
	return Original(r.document.Value(originalKeyPrefix + string(path)))
}

func (r *records) setInstance(path Path, name instance.Name) error {
	return r.save(storage.LinkedKeyPrefix+string(path), string(name))
}

func (r *records) setOriginal(path Path, original Original) error {
	return r.save(originalKeyPrefix+string(path), string(original))
}

// setMissing describes only the instance that is starting to be used.
func (r *records) setMissing(name instance.Name, paths []string) error {
	if name == "" {
		r.document.Unset(keyMissingFor)
		r.document.Unset(keyMissingPaths)
		return r.document.Write(r.file)
	}
	err := errors.Join(
		r.document.Set(keyMissingFor, string(name)),
		r.document.Set(keyMissingPaths, strings.Join(paths, ",")),
	)
	if err != nil {
		return err
	}
	return r.document.Write(r.file)
}

func (r *records) wasMissing(name instance.Name, path Path) bool {
	return name != "" &&
		r.document.Value(keyMissingFor) == string(name) &&
		slices.Contains(strings.Split(r.document.Value(keyMissingPaths), ","), string(path))
}

func (r *records) save(key, value string) error {
	if err := errors.Join(r.document.Set(keyMinecraftPath, r.minecraft), r.document.Set(key, value)); err != nil {
		return err
	}
	return r.document.Write(r.file)
}

func (r *records) forgetInstance(path Path) error {
	return r.forget(storage.LinkedKeyPrefix + string(path))
}

func (r *records) forgetOriginal(path Path) error {
	return r.forget(originalKeyPrefix + string(path))
}

func (r *records) forget(key string) error {
	r.document.Unset(key)
	if len(r.paths()) == 0 {
		r.document.Unset(keyMinecraftPath)
	}
	return r.document.Write(r.file)
}
