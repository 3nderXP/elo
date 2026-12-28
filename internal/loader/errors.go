package loader

import "github.com/3nderXP/elo/internal/instance"

type NotInstalledError struct {
	Loader instance.Loader
	Cause  error
}

func (e NotInstalledError) Error() string {
	return string(e.Loader) + " was not installed: " + e.Cause.Error()
}

func (e NotInstalledError) Unwrap() error { return e.Cause }

// NoReleaseError is about a loader that does not have the version of the game yet.
type NoReleaseError struct{ Target instance.Target }

func (e NoReleaseError) Error() string { return "no loader for " + e.Target.String() }

// InvalidDescriptionError is about a file of the loader that is not the one that Elo asked for.
type InvalidDescriptionError struct{ Loader instance.Loader }

func (e InvalidDescriptionError) Error() string {
	return "invalid description of " + string(e.Loader)
}

// OccupiedError is about a file that exists and is not a version that a launcher can start.
type OccupiedError struct{ Path string }

func (e OccupiedError) Error() string { return "already exists: " + e.Path }
