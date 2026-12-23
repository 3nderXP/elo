// Package explain puts the errors and data of the core into the user's language.
package explain

import (
	"context"
	"errors"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

type Explanation func(error) (text string, matches bool)

// When explains errors of type E.
func When[E error](explain func(E) string) Explanation {
	return func(err error) (string, bool) {
		if match, ok := errors.AsType[E](err); ok {
			return explain(match), true
		}
		return "", false
	}
}

// Separate returns the errors that errors.Join put together.
func Separate(err error) []error {
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		return joined.Unwrap()
	}
	return []error{err}
}

// Error explains an error of the core, or one of the interface's own. Errors from
// the operating system have no translation and keep their own text.
func Error(err error, messages i18n.Messages, own ...Explanation) string {
	// It contains one of the others, so it must be recognized first.
	if incomplete, ok := errors.AsType[link.IncompleteError](err); ok {
		return messages.Errors.Incomplete(Error(incomplete.Cause, messages, own...))
	}
	for _, explain := range append(own, explanations(messages.Errors)...) {
		if text, matches := explain(err); matches {
			return text
		}
	}
	return err.Error()
}

func explanations(text i18n.ErrorMessages) []Explanation {
	return []Explanation{
		When(func(settings.NotInitializedError) string { return text.NotInitialized }),
		When(func(e settings.AlreadyInitializedError) string { return text.AlreadyInitialized(string(e.Home)) }),
		When(func(e settings.DirectoryNotFoundError) string { return text.DirectoryNotFound(e.Path) }),
		When(func(e settings.MinecraftPathMissingError) string { return text.NoMinecraftPath(e.File) }),

		When(func(storage.NewlineInValueError) string { return text.NewlineInValue }),
		When(func(e storage.OverlapError) string { return text.Overlap(e.Path, e.Other) }),

		When(func(instance.InvalidNameError) string { return text.InvalidInstanceName }),
		When(func(e instance.AlreadyExistsError) string { return text.InstanceExists(string(e.Name)) }),
		When(func(e instance.NotFoundError) string { return text.InstanceNotFound(string(e.Name)) }),
		When(func(e instance.ActiveError) string { return text.InstanceActive(string(e.Name)) }),

		When(func(link.InvalidModeError) string { return text.InvalidMode }),
		When(func(e link.InvalidPathError) string { return text.InvalidManagedPath(e.Text) }),
		When(func(e link.ForeignLinkError) string { return text.ForeignLink(e.Path, e.Target) }),
		When(func(e link.ReplacedLinkError) string { return text.ReplacedLink(e.Path) }),
		When(func(e link.UnexpectedFileError) string { return text.UnexpectedFile(e.Path) }),
		When(func(e link.BlockedParentError) string { return text.BlockedParent(e.Path) }),
		When(func(e link.BackupExistsError) string { return text.BackupExists(e.Path, e.Backup) }),
		When(func(e link.BackupMissingError) string { return text.BackupMissing(string(e.Path), e.Backup) }),
		When(func(e link.UnknownOriginalError) string {
			return text.UnknownOriginal(string(e.Path), string(e.Original))
		}),
		When(func(e link.ChangedError) string { return text.ChangedMeanwhile(e.Path) }),
		When(func(e link.MinecraftChangedError) string { return text.MinecraftChanged(e.Recorded, e.Configured) }),
		When(func(e link.InterruptedMoveError) string { return text.InterruptedMove(e.Path, e.Aside) }),
		When(func(e link.LinksUnsupportedError) string { return text.LinksUnsupported(e.Directory, e.Cause.Error()) }),
		When(func(link.BusyError) string { return text.Busy }),
		When(func(link.PartialResetError) string { return text.PartialReset }),

		When(func(addon.InvalidTypeError) string { return text.InvalidAddonType }),
		When(func(addon.InvalidPlatformError) string { return text.InvalidPlatform }),
		When(func(addon.InvalidLimitError) string { return text.InvalidLimit }),
		When(func(addon.InvalidPathError) string { return text.InvalidAddonPath }),
		When(func(e addon.UnknownProviderError) string { return text.UnknownProvider(e.Name) }),
		When(func(e addon.ProviderError) string { return providerFailure(e, text) }),
		When(func(e addon.ProjectNotFoundError) string { return text.ProjectNotFound(e.Text) }),
		When(func(e addon.NoCompatibleReleaseError) string { return text.NoCompatibleRelease(e.Name) }),
		When(func(addon.ShaderPlatformNeededError) string { return text.ShaderPlatformNeeded }),
		When(func(addon.PlatformNotAllowedError) string { return text.PlatformNotAllowed }),
		When(func(e addon.UnsupportedTypeError) string { return text.UnsupportedAddonType(e.Name, string(e.Type)) }),
		When(func(e addon.CollisionError) string { return text.Collision(paths(e.Files)) }),
		When(func(e addon.CorruptDownloadError) string { return text.CorruptDownload(e.Name) }),
		When(func(e addon.ChangedError) string { return text.AddonChanged(e.File.String()) }),
		When(func(e addon.NotInstalledError) string { return text.AddonNotInstalled(e.Text) }),
		When(func(e addon.NotRegularError) string { return text.NotRegularFile(e.File.String()) }),
		When(func(e addon.AlreadyManagedError) string { return text.AlreadyManaged(e.File.String()) }),
		When(func(e addon.ModifiedError) string { return text.AddonModified(e.File.String()) }),
		When(func(e addon.InvalidRegistryError) string { return text.InvalidRegistryEntry(string(e.Key)) }),
	}
}

// providerFailure does not blame the connection when the user interrupted it.
func providerFailure(err addon.ProviderError, text i18n.ErrorMessages) string {
	if errors.Is(err, context.Canceled) {
		return text.Interrupted
	}
	return text.ProviderFailed(err.Provider, err.Cause.Error())
}

func paths(files []addon.File) []string {
	texts := make([]string, len(files))
	for i, file := range files {
		texts[i] = file.String()
	}
	return texts
}
