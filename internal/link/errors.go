package link

type InvalidPathError struct {
	Text string
}

func (e InvalidPathError) Error() string { return "invalid managed path: " + e.Text }

type InvalidModeError struct {
	Text string
}

func (e InvalidModeError) Error() string { return "invalid activation mode: " + e.Text }

// ForeignLinkError reports a link that Elo did not create.
type ForeignLinkError struct {
	Path   string
	Target string
}

func (e ForeignLinkError) Error() string { return "foreign link: " + e.Path + " -> " + e.Target }

// ReplacedLinkError reports a link of Elo that became a real file or directory.
type ReplacedLinkError struct {
	Path string
}

func (e ReplacedLinkError) Error() string { return "link was replaced: " + e.Path }

// UnexpectedFileError reports a path that should be empty, according to the records.
type UnexpectedFileError struct {
	Path string
}

func (e UnexpectedFileError) Error() string { return "path should be empty: " + e.Path }

// BlockedParentError reports a parent that is not a real directory.
type BlockedParentError struct {
	Path string
}

func (e BlockedParentError) Error() string { return "not a real directory: " + e.Path }

// BackupExistsError reports a path that has both a file and a backup.
type BackupExistsError struct {
	Path   string
	Backup string
}

func (e BackupExistsError) Error() string { return "backup already exists: " + e.Backup }

type BackupMissingError struct {
	Path   Path
	Backup string
}

func (e BackupMissingError) Error() string { return "backup is missing: " + e.Backup }

type UnknownOriginalError struct {
	Path     Path
	Original Original
}

func (e UnknownOriginalError) Error() string {
	return "unknown original state of " + string(e.Path) + ": " + string(e.Original)
}

// ChangedError reports a path that is not as it was when the user confirmed.
type ChangedError struct {
	Path string
}

func (e ChangedError) Error() string { return "changed since it was checked: " + e.Path }

// MinecraftChangedError reports records made for another Minecraft directory.
type MinecraftChangedError struct {
	Recorded   string
	Configured string
}

func (e MinecraftChangedError) Error() string {
	return "records are for " + e.Recorded + ", not " + e.Configured
}

// InterruptedMoveError reports files left aside by an interrupted move that
// cannot go back, because something new took their place.
type InterruptedMoveError struct {
	Path  string
	Aside string
}

func (e InterruptedMoveError) Error() string { return e.Path + " is in the way of " + e.Aside }

// LinksUnsupportedError reports a directory where links cannot be made.
type LinksUnsupportedError struct {
	Directory string
	Cause     error
}

func (e LinksUnsupportedError) Error() string {
	return "cannot make links in " + e.Directory + ": " + e.Cause.Error()
}
func (e LinksUnsupportedError) Unwrap() error { return e.Cause }

// LinksForbiddenError reports that the system lets only some users make links. Windows lets
// administrators, and everybody in Developer Mode.
type LinksForbiddenError struct {
	Directory string
}

func (e LinksForbiddenError) Error() string { return "not allowed to make links in " + e.Directory }

// InUseError reports a file that another program has open, where the system does not let it change.
type InUseError struct {
	Path string
}

func (e InUseError) Error() string { return "in use by another program: " + e.Path }

// BusyError reports that another Elo process is changing something.
type BusyError struct{}

func (BusyError) Error() string { return "another Elo process is working" }

// PartialResetError accompanies the problems of the paths that were not released.
type PartialResetError struct{}

func (PartialResetError) Error() string { return "some paths were not released" }

// IncompleteError reports an operation that stopped after changing something.
// Repeating it, or a reset, continues from there.
type IncompleteError struct {
	Cause error
}

func (e IncompleteError) Error() string { return "incomplete: " + e.Cause.Error() }
func (e IncompleteError) Unwrap() error { return e.Cause }

// StillManagingError means that the original files must be restored first.
type StillManagingError struct{}

func (StillManagingError) Error() string { return "the current directory is still managed" }

// NotChoosableError reports a path whose owner never changes: a standard folder, or
// something of the game, the launcher, or an account.
type NotChoosableError struct {
	Path Path
}

func (e NotChoosableError) Error() string { return "the owner cannot change: " + string(e.Path) }
