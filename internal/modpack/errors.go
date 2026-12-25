package modpack

import (
	"strings"

	"github.com/3nderXP/elo/internal/instance"
)

// InvalidArchiveError reports a file that is not a modpack, or is damaged.
type InvalidArchiveError struct {
	Path string
}

func (e InvalidArchiveError) Error() string { return "invalid modpack: " + e.Path }

// InvalidIndexError reports a description that Elo cannot trust or understand.
type InvalidIndexError struct{}

func (InvalidIndexError) Error() string { return "invalid modpack index" }

type UnsafePathError struct {
	Path string
}

func (e UnsafePathError) Error() string { return "unsafe path in modpack: " + e.Path }

// UnsupportedPathError reports a file in a place that Elo cannot link to the game.
type UnsupportedPathError struct {
	Path string
}

func (e UnsupportedPathError) Error() string { return "unsupported path in modpack: " + e.Path }

type UntrustedAddressError struct {
	Address string
}

func (e UntrustedAddressError) Error() string { return "untrusted address in modpack: " + e.Address }

type NotAModpackError struct {
	Name string
}

func (e NotAModpackError) Error() string { return "not a modpack: " + e.Name }

// CorruptFileError reports a file that no address had with the right content.
type CorruptFileError struct {
	Path string
}

func (e CorruptFileError) Error() string { return "download failed or is corrupt: " + e.Path }

// CollisionError reports files that an installation would have to overwrite.
type CollisionError struct {
	Paths []string
}

func (e CollisionError) Error() string { return "files already exist: " + strings.Join(e.Paths, ", ") }

// IncompatibleError reports an instance with content for another game.
type IncompatibleError struct {
	Name     instance.Name
	Current  instance.Target
	Required instance.Target
}

func (e IncompatibleError) Error() string {
	return "the modpack needs " + e.Required.String() + ", but " + string(e.Name) + " has " + e.Current.String()
}

// VersionUnknownError means that a modpack cannot say which game it is for.
type VersionUnknownError struct{}

func (VersionUnknownError) Error() string { return "the instance has no Minecraft version" }

type LoaderVersionNeededError struct {
	Loader instance.Loader
}

func (e LoaderVersionNeededError) Error() string { return "unknown version of " + string(e.Loader) }

// UnsupportedLoaderError reports a mod loader that the format does not have.
type UnsupportedLoaderError struct {
	Loader instance.Loader
}

func (e UnsupportedLoaderError) Error() string { return "modpacks cannot use " + string(e.Loader) }
