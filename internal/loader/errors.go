package loader

import (
	"errors"

	"github.com/3nderXP/elo/internal/instance"
)

type NotInstalledError struct {
	Loader instance.Loader
	Cause  error
}

func (e NotInstalledError) Error() string {
	return string(e.Loader) + " was not installed: " + e.Cause.Error()
}

func (e NotInstalledError) Unwrap() error { return e.Cause }

// NoReleaseError is about a loader that does not exist for the version of the game. Release is empty
// when none does.
type NoReleaseError struct{ Wanted }

func (e NoReleaseError) Error() string { return "no loader " + e.Release + " for " + e.Target.String() }

// InvalidDescriptionError is about a file of the loader that is not the one that Elo asked for.
type InvalidDescriptionError struct{ Loader instance.Loader }

func (e InvalidDescriptionError) Error() string {
	return "invalid description of " + string(e.Loader)
}

// OccupiedError is about a file that exists and is not a version that a launcher can start.
type OccupiedError struct{ Path string }

func (e OccupiedError) Error() string { return "already exists: " + e.Path }

// TooOldError is about a release that has to be joined with the game itself.
type TooOldError struct{ Wanted }

func (e TooOldError) Error() string { return "too old to install: " + e.Target.String() }

// ErrNoJava is what runs an installer without finding Java.
var ErrNoJava = errors.New("java was not found")

// NoJavaError is about a loader whose installer has nothing to run it.
type NoJavaError struct{ Wanted }

func (e NoJavaError) Error() string { return "java was not found for " + e.Target.String() }

// InstallerError is about the program of a loader that did not finish.
type InstallerError struct{ Cause error }

func (e InstallerError) Error() string { return "the installer failed: " + e.Cause.Error() }

func (e InstallerError) Unwrap() error { return e.Cause }
