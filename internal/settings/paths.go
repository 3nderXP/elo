package settings

import (
	"errors"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/storage"
)

const (
	keyOwnPaths    = "OWN_PATHS"
	keyCommonPaths = "COMMON_PATHS"

	pathSeparator = ","
)

// OwnPaths are what the user wants separate in each instance.
func (s Settings) OwnPaths() []string { return s.paths(keyOwnPaths) }

// CommonPaths are what the user wants to be the same in every instance.
func (s Settings) CommonPaths() []string { return s.paths(keyCommonPaths) }

func (s Settings) paths(key string) []string {
	return slices.DeleteFunc(strings.Split(s.document.Value(key), pathSeparator), func(path string) bool { return path == "" })
}

// ChoosePath replaces an earlier choice about the same path. The caller must have the
// lock, and a path without a comma.
func ChoosePath(home storage.Home, path string, isOwn bool) error {
	current, err := Load(home)
	if err != nil {
		return err
	}
	without := func(paths []string) []string {
		return slices.DeleteFunc(paths, func(other string) bool { return other == path })
	}
	own, common := without(current.OwnPaths()), without(current.CommonPaths())
	if isOwn {
		own = append(own, path)
	} else {
		common = append(common, path)
	}
	err = errors.Join(
		current.document.Set(keyOwnPaths, strings.Join(own, pathSeparator)),
		current.document.Set(keyCommonPaths, strings.Join(common, pathSeparator)),
	)
	if err != nil {
		return err
	}
	return current.document.Write(current.file)
}
