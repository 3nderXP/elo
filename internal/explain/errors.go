// Package explain puts the errors and data of the core into the user's language.
package explain

import (
	"context"
	"errors"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/gift"
	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/i18n"
	"github.com/3nderXP/elo/internal/icon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/loader"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/parcel"
	"github.com/3nderXP/elo/internal/replica"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
	"github.com/3nderXP/elo/internal/update"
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
	// These contain one of the others, so they must be recognized first.
	if incomplete, ok := errors.AsType[link.IncompleteError](err); ok {
		return messages.Errors.Incomplete(Error(incomplete.Cause, messages, own...))
	}
	if missing, ok := errors.AsType[loader.NotInstalledError](err); ok && canInstallByHand(missing) {
		return messages.Errors.LoaderNotInstalled(LoaderName(missing.Loader), Error(missing.Cause, messages, own...))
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
		// Before the others, because it may be the cause of a ProviderError.
		func(err error) (string, bool) { return text.Interrupted, errors.Is(err, context.Canceled) },

		When(func(update.NotInstalledError) string { return text.NotInstalled }),
		When(func(e update.OccupiedPathError) string { return text.OccupiedPath(e.Path) }),
		When(func(e update.TerminalNotFoundError) string { return text.TerminalNotFound(e.Command) }),
		When(func(e update.WindowNotOpenedError) string { return text.WindowNotOpened(e.Terminal) }),
		When(func(e update.InvalidVersionError) string { return text.InvalidVersion(e.Text) }),
		When(func(e update.InvalidRepositoryError) string { return text.InvalidRepository(e.Text) }),
		When(func(e update.ReleaseNotFoundError) string { return text.ReleaseNotFound(string(e.Version)) }),
		When(func(e update.CorruptDownloadError) string { return text.CorruptRelease(e.File) }),
		When(func(e update.ReleasesError) string { return text.ReleasesFailed(e.Cause.Error()) }),
		When(func(e update.SetupFailedError) string { return text.UpdateFailed(e.Cause.Error()) }),
		When(func(e update.UnsafeHomeError) string { return text.UnsafeHome(e.Path) }),
		When(func(e update.DataInsideError) string { return text.DataInside(e.Path) }),

		When(func(gift.InvalidCodeError) string { return text.InvalidCode }),
		When(func(gift.UnknownCodeError) string { return text.UnknownCode }),
		When(func(gift.DamagedError) string { return text.DamagedGift }),
		When(func(gift.NewerError) string { return text.NewerGift }),
		When(func(e gift.ShelfError) string { return text.GiftsFailed(e.Cause.Error()) }),

		When(func(settings.NotInitializedError) string { return text.NotInitialized }),
		When(func(e settings.AlreadyInitializedError) string { return text.AlreadyInitialized(string(e.Home)) }),
		When(func(e settings.DirectoryNotFoundError) string { return text.DirectoryNotFound(e.Path) }),
		When(func(e launcher.NotFoundError) string { return text.LauncherNotFound(e.Text) }),
		When(func(e launcher.NotProgramError) string { return text.LauncherNotProgram(e.Path) }),
		When(func(e launcher.NotExecutableError) string { return text.LauncherNotExecutable(e.Path) }),
		// Before NotOpenedError, because they may be its cause.
		When(func(launcher.JavaMissingError) string { return text.JavaMissing }),
		When(func(launcher.RightsKeptError) string { return text.RightsKept }),
		When(func(e launcher.HiddenInstancesError) string { return text.HiddenInstances(e.Name, e.Command) }),
		When(func(e launcher.NotOpenedError) string { return text.LauncherNotOpened(e.Name, e.Cause.Error()) }),
		When(func(settings.MinecraftPathMissingError) string { return text.NoMinecraftPath }),

		When(func(e loader.NoReleaseError) string {
			return text.NoLoaderRelease(releaseOf(e.Wanted), string(e.Target.Version))
		}),
		When(func(e loader.TooOldError) string {
			return text.LoaderTooOld(LoaderName(e.Target.Loader), string(e.Target.Version))
		}),
		When(func(e loader.NoJavaError) string {
			return text.LoaderNeedsJava(LoaderName(e.Target.Loader), string(e.Target.Version))
		}),
		When(func(e loader.InstallerError) string { return text.InstallerFailed(e.Cause.Error()) }),
		When(func(e loader.InvalidDescriptionError) string { return text.InvalidLoaderFile(LoaderName(e.Loader)) }),
		When(func(e loader.OccupiedError) string { return text.OccupiedPath(e.Path) }),

		When(func(storage.NewlineInValueError) string { return text.NewlineInValue }),
		When(func(e storage.OverlapError) string { return text.Overlap(e.Path, e.Other) }),

		When(func(instance.InvalidNameError) string { return text.InvalidInstanceName }),
		When(func(instance.InvalidVersionError) string { return text.InvalidMinecraftVersion }),
		When(func(e instance.ReservedNameError) string { return text.ReservedInstanceName(string(e.Name)) }),
		When(func(e instance.AlreadyExistsError) string { return text.InstanceExists(string(e.Name)) }),
		When(func(e instance.NotFoundError) string { return text.InstanceNotFound(string(e.Name)) }),
		When(func(e instance.ActiveError) string { return text.InstanceActive(string(e.Name)) }),

		When(func(e storage.FileExistsError) string { return text.FileExists(e.Path) }),
		When(func(e storage.FileNotFoundError) string { return text.FileNotFound(e.Path) }),
		When(func(e storage.FolderMissingError) string { return text.FolderMissing(e.Path) }),
		When(func(e parcel.InvalidParcelError) string { return text.InvalidParcel(e.Path) }),
		When(func(parcel.NewerFormatError) string { return text.NewerParcel }),
		When(func(modpack.VersionUnknownError) string { return text.PackNeedsVersion }),
		When(func(e modpack.LoaderVersionNeededError) string { return text.PackNeedsLoader(string(e.Loader)) }),
		When(func(e modpack.UnsupportedLoaderError) string { return text.PackWithoutLoader(string(e.Loader)) }),

		When(func(e replica.InUseError) string { return text.MinecraftInUse(string(e.Name)) }),
		When(func(e replica.NothingFoundError) string { return text.NothingToCopy(e.Path) }),

		When(func(link.InvalidModeError) string { return text.InvalidMode }),
		When(func(e link.InvalidPathError) string { return text.InvalidManagedPath(e.Text) }),
		When(func(e link.NotChoosableError) string { return text.NotChoosable(string(e.Path)) }),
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
		When(func(link.LinksForbiddenError) string { return text.LinksForbidden }),
		When(func(e link.InUseError) string { return text.InUse(e.Path) }),
		When(func(link.BusyError) string { return text.Busy }),
		When(func(link.StillManagingError) string { return text.StillManaging }),
		When(func(link.PartialResetError) string { return text.PartialReset }),

		When(func(addon.InvalidTypeError) string { return text.InvalidAddonType }),
		When(func(addon.InvalidPlatformError) string { return text.InvalidPlatform }),
		When(func(addon.InvalidLimitError) string { return text.InvalidLimit }),
		When(func(addon.InvalidPathError) string { return text.InvalidAddonPath }),
		When(func(e addon.UnknownProviderError) string { return text.UnknownProvider(e.Name) }),
		When(func(e addon.ModpacksOnlyError) string { return text.NotPreferable(e.Name) }),
		When(func(e addon.ProviderError) string { return text.ProviderFailed(e.Provider, e.Cause.Error()) }),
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
		When(func(addon.InvalidChannelError) string { return text.InvalidChannel }),
		When(func(e addon.ReleaseNotFoundError) string { return text.NoRelease(e.Name, e.Release) }),
		When(func(e addon.NothingToUndoError) string { return text.NothingToUndo(string(e.Instance)) }),
		When(func(addon.HistoryChangedError) string { return text.HistoryChanged }),
		When(func(e history.InterruptedError) string { return text.ChangeInterrupted(e.Instance) }),

		When(func(e icon.NotAnImageError) string { return text.NotAnImage(e.Path) }),
		When(func(e icon.TooLargeError) string { return text.ImageTooLarge(e.Path, e.Side) }),

		When(func(e modpack.InvalidArchiveError) string { return text.InvalidModpack(e.Path) }),
		When(func(modpack.InvalidIndexError) string { return text.InvalidModpackIndex }),
		When(func(e modpack.UnsafePathError) string { return text.UnsafeModpackPath(e.Path) }),
		When(func(e modpack.UnsupportedPathError) string { return text.UnsupportedModpackPath(e.Path) }),
		When(func(e modpack.UntrustedAddressError) string { return text.UntrustedAddress(e.Address) }),
		When(func(e modpack.NotAModpackError) string { return text.NotAModpack(e.Name) }),
		When(func(modpack.InvalidListingError) string { return text.InvalidListing }),
		When(func(e modpack.CorruptFileError) string { return text.CorruptDownload(e.Path) }),
		When(func(e modpack.CollisionError) string { return text.Collision(e.Paths) }),
		When(func(e modpack.NoModpackError) string { return text.NoModpack(string(e.Name)) }),
		When(func(e modpack.NoSourceError) string { return text.ModpackFromFile(e.Modpack) }),
		When(func(e modpack.OtherModpackError) string { return text.OtherModpack(e.Installed, e.Found) }),
		When(func(e modpack.InUseError) string { return text.NotAFile(e.Path) }),
		When(func(e modpack.ChangedError) string { return text.ModpackFilesChange(string(e.Name)) }),
		When(func(e modpack.IncompatibleError) string {
			return text.IncompatibleModpack(e.Required.String(), string(e.Name), e.Current.String())
		}),
	}
}

func paths(files []addon.File) []string {
	texts := make([]string, len(files))
	for i, file := range files {
		texts[i] = file.String()
	}
	return texts
}
