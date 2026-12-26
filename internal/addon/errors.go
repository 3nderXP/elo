package addon

import "strings"

type InvalidTypeError struct {
	Text string
}

func (e InvalidTypeError) Error() string { return "invalid addon type: " + e.Text }

type InvalidPlatformError struct {
	Text string
}

func (e InvalidPlatformError) Error() string { return "invalid shader platform: " + e.Text }

type InvalidChannelError struct {
	Text string
}

func (e InvalidChannelError) Error() string { return "invalid release channel: " + e.Text }

type InvalidLimitError struct{}

func (InvalidLimitError) Error() string { return "invalid number of results" }

// InvalidPathError reports a path that is not a file directly in an addon folder.
type InvalidPathError struct {
	Text string
}

func (e InvalidPathError) Error() string { return "invalid addon path: " + e.Text }

type UnknownProviderError struct {
	Name string
}

func (e UnknownProviderError) Error() string { return "unknown provider: " + e.Name }

// ModpacksOnlyError reports a provider that cannot be the preferred one.
type ModpacksOnlyError struct {
	Name string
}

func (e ModpacksOnlyError) Error() string { return "only has modpacks: " + e.Name }

// ProviderError reports a provider that did not answer, or answered something wrong.
type ProviderError struct {
	Provider string
	Cause    error
}

func (e ProviderError) Error() string { return e.Provider + " failed: " + e.Cause.Error() }

func (e ProviderError) Unwrap() error { return e.Cause }

type ProjectNotFoundError struct {
	Text string
}

func (e ProjectNotFoundError) Error() string { return "project not found: " + e.Text }

type NoCompatibleReleaseError struct {
	Name string
}

func (e NoCompatibleReleaseError) Error() string { return "no compatible release: " + e.Name }

type ShaderPlatformNeededError struct{}

func (ShaderPlatformNeededError) Error() string { return "a shader needs a platform" }

type PlatformNotAllowedError struct{}

func (PlatformNotAllowedError) Error() string { return "only shaders have a platform" }

type UnsupportedTypeError struct {
	Name string
	Type Type
}

func (e UnsupportedTypeError) Error() string {
	return e.Name + " has an unsupported type: " + string(e.Type)
}

// CollisionError reports files that an installation would have to overwrite.
type CollisionError struct {
	Files []File
}

func (e CollisionError) Error() string {
	names := make([]string, len(e.Files))
	for i, file := range e.Files {
		names[i] = file.String()
	}
	return "files already exist: " + strings.Join(names, ", ")
}

// CorruptDownloadError reports a download that is not the file the provider described.
type CorruptDownloadError struct {
	Name string
}

func (e CorruptDownloadError) Error() string { return "corrupt download: " + e.Name }

// ChangedError reports a file that is not as it was when the user was asked.
type ChangedError struct {
	File File
}

func (e ChangedError) Error() string { return "changed meanwhile: " + e.File.String() }

type NotInstalledError struct {
	Text string
}

func (e NotInstalledError) Error() string { return "addon not installed: " + e.Text }

// NotRegularError reports a path that has no file, or has a link or a directory.
type NotRegularError struct {
	File File
}

func (e NotRegularError) Error() string { return "not a regular file: " + e.File.String() }

type AlreadyManagedError struct {
	File File
}

func (e AlreadyManagedError) Error() string { return "already managed: " + e.File.String() }

type ModifiedError struct {
	File File
}

func (e ModifiedError) Error() string { return "modified by the user: " + e.File.String() }

type InvalidRegistryError struct {
	Key Key
}

func (e InvalidRegistryError) Error() string { return "invalid registry entry: " + string(e.Key) }

// ReleaseNotFoundError reports a version that a project does not have.
type ReleaseNotFoundError struct {
	Name    string
	Release string
}

func (e ReleaseNotFoundError) Error() string { return e.Name + " has no version " + e.Release }
