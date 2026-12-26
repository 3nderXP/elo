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

// InvalidListingError reports a list of files of a provider that Elo cannot trust or
// understand.
type InvalidListingError struct{}

func (InvalidListingError) Error() string { return "invalid list of files" }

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

// NoModpackError reports an instance that did not come from a modpack.
type NoModpackError struct{ Name instance.Name }

func (e NoModpackError) Error() string { return "no modpack in " + string(e.Name) }

// NoSourceError means that nobody can be asked for a newer version.
type NoSourceError struct{ Modpack string }

func (e NoSourceError) Error() string { return "the modpack came from a file: " + e.Modpack }

// OtherModpackError reports a file of another modpack.
type OtherModpackError struct{ Installed, Found string }

func (e OtherModpackError) Error() string { return e.Found + " is not " + e.Installed }

// InUseError reports something that is not a file where the modpack needs one.
type InUseError struct{ Path string }

func (e InUseError) Error() string { return "not a file: " + e.Path }

// ChangedError reports files that changed after the plan was shown.
type ChangedError struct{ Name instance.Name }

func (e ChangedError) Error() string { return "files changed meanwhile in " + string(e.Name) }
