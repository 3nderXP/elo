package update

import "fmt"

// NotInstalledError means that the program did not come from the installer, such as one
// that a developer built.
type NotInstalledError struct{}

func (NotInstalledError) Error() string { return "this program was not installed" }

// UnsupportedSystemError means that the system has no installer yet.
type UnsupportedSystemError struct{}

func (UnsupportedSystemError) Error() string { return "installing is not supported on this system" }

// OccupiedPathError means that something that Elo did not create is in the way.
type OccupiedPathError struct{ Path string }

func (e OccupiedPathError) Error() string { return e.Path + " exists and does not belong to Elo" }

type TerminalNotFoundError struct{ Command string }

func (e TerminalNotFoundError) Error() string { return "terminal not found: " + e.Command }

// WindowNotOpenedError means that a terminal said that it could not open.
type WindowNotOpenedError struct {
	Terminal string
	Cause    error
}

func (e WindowNotOpenedError) Error() string {
	return e.Terminal + " did not open: " + e.Cause.Error()
}
func (e WindowNotOpenedError) Unwrap() error { return e.Cause }

type InvalidVersionError struct{ Text string }

func (e InvalidVersionError) Error() string { return "invalid version: " + e.Text }

type InvalidRepositoryError struct{ Text string }

func (e InvalidRepositoryError) Error() string { return "invalid repository: " + e.Text }

// FileMissingError means that a release does not have a file.
type FileMissingError struct {
	Version Version
	File    string
}

func (e FileMissingError) Error() string { return fmt.Sprintf("%s has no %s", e.Version, e.File) }

type ReleaseNotFoundError struct{ Version Version }

func (e ReleaseNotFoundError) Error() string { return "release not found: " + string(e.Version) }

// CorruptDownloadError means that a file is not the one that was published.
type CorruptDownloadError struct{ File string }

func (e CorruptDownloadError) Error() string { return e.File + " is corrupt" }

// ReleasesError means that the releases could not be reached.
type ReleasesError struct{ Cause error }

func (e ReleasesError) Error() string { return "cannot reach the releases: " + e.Cause.Error() }
func (e ReleasesError) Unwrap() error { return e.Cause }

// SetupFailedError means that the new version could not install itself. The previous one
// stays in use.
type SetupFailedError struct{ Cause error }

func (e SetupFailedError) Error() string { return "the update failed: " + e.Cause.Error() }
func (e SetupFailedError) Unwrap() error { return e.Cause }

// UnsafeHomeError refuses to delete a directory that has more than the data of Elo.
type UnsafeHomeError struct{ Path string }

func (e UnsafeHomeError) Error() string { return "refusing to delete " + e.Path }

// DataInsideError means that removing the program would delete the data of the user.
type DataInsideError struct{ Path string }

func (e DataInsideError) Error() string { return e.Path + " is inside the installation" }
