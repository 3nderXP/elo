// Package update installs, updates, and removes the program itself.
package update

import (
	"os"
	"path/filepath"
	"regexp"

	"github.com/3nderXP/elo/internal/storage"
)

const (
	// ProgramName is the executable inside a release.
	ProgramName = "elo"
	// legacyProgramName is how the Bash version calls it. Its links and shortcuts may
	// still exist.
	legacyProgramName = "elo.sh"
	// bashInterfaceFile exists only in releases of the Bash version.
	bashInterfaceFile = "lib/interactive.sh"
)

var releaseName = regexp.MustCompile(`^[0-9]{14}-[0-9]+$`)

// Installation is a directory with releases side by side, one of them in use:
//
//	install.conf
//	current -> releases/<id>
//	releases/<id>/elo
//
// The Bash version uses the same one, so each version can replace the other.
type Installation struct{ root string }

func (i Installation) manifestFile() string { return filepath.Join(i.root, "install.conf") }
func (i Installation) current() string      { return filepath.Join(i.root, "current") }
func (i Installation) releases() string     { return filepath.Join(i.root, "releases") }
func (i Installation) tools() string        { return filepath.Join(i.root, "tools") }

// gum returns the private copies that the installer of the Bash version downloaded.
func (i Installation) gum() ([]string, error) {
	return filepath.Glob(filepath.Join(i.tools(), "gum-*"))
}

// Program is the path of the release in use, whichever it is.
func (i Installation) Program() string { return filepath.Join(i.current(), ProgramName) }

// Icon is the image of the shortcut.
func (i Installation) Icon() string { return filepath.Join(i.current(), iconFile) }

// Locate finds the installation that a running program belongs to.
func Locate(executable string) (Installation, error) {
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return Installation{}, err
	}
	release := filepath.Dir(resolved)
	found := Installation{root: filepath.Dir(filepath.Dir(release))}
	active, err := filepath.EvalSymlinks(found.current())
	if err != nil || active != release || filepath.Dir(release) != found.releases() {
		return Installation{}, NotInstalledError{}
	}
	if _, err := os.Stat(found.manifestFile()); err != nil {
		return Installation{}, NotInstalledError{}
	}
	return found, nil
}

// Shortcut is the last choice of the user.
func (i Installation) Shortcut() (Shortcut, error) {
	saved, err := i.readManifest()
	return saved.shortcut, err
}

// ChangeTerminal makes the shortcut open another terminal. Without one there is no
// shortcut.
func (i Installation) ChangeTerminal(desktop Desktop, chosen Terminal) error {
	saved, err := i.readManifest()
	if err != nil {
		return err
	}
	change := Setup{installer: Installer{Desktop: desktop}, installation: i, next: saved, previous: saved.shortcut}
	if err := change.UseTerminal(chosen); err != nil {
		return err
	}
	if err := change.next.write(i.manifestFile()); err != nil {
		return err
	}
	return change.replaceShortcut(filepath.Join(saved.commandFolder, ProgramName))
}

const (
	keyRepository      = "REPOSITORY"
	keyCommandFolder   = "BIN_DIR"
	keyVersion         = "CURRENT_VERSION"
	keyShortcutEnabled = "SHORTCUT_ENABLED"
	keyShortcutPath    = "SHORTCUT_PATH"
	keyTerminalID      = "TERMINAL_ID"
	keyTerminalCommand = "TERMINAL_COMMAND"
	keyTerminalMode    = "TERMINAL_MODE"
	// keyTerminalArguments exists since v0.12.0. Older versions choose another terminal.
	keyTerminalArguments = "TERMINAL_ARGUMENTS"
	// keyLaunchFile has the name from when only Warp needed a file.
	keyLaunchFile = "WARP_CONFIG_PATH"
)

// manifest has the choices of the installation. What it does not know is kept, such as
// the path of Gum, which the Bash version needs if the user goes back to it.
type manifest struct {
	document      storage.Document
	repository    string
	commandFolder string
	version       string
	shortcut      Shortcut
	// isShortcutChosen is false in installations older than shortcuts.
	isShortcutChosen bool
}

func (i Installation) readManifest() (manifest, error) {
	document, err := storage.ReadDocument(i.manifestFile())
	if err != nil {
		return manifest{}, err
	}
	enabled := document.Value(keyShortcutEnabled)
	return manifest{
		document:      document,
		repository:    document.Value(keyRepository),
		commandFolder: document.Value(keyCommandFolder),
		version:       document.Value(keyVersion),
		shortcut: Shortcut{
			IsEnabled:  enabled == "1",
			Path:       document.Value(keyShortcutPath),
			LaunchFile: document.Value(keyLaunchFile),
			Terminal: Terminal{
				ID:        document.Value(keyTerminalID),
				Command:   document.Value(keyTerminalCommand),
				Mode:      LaunchMode(document.Value(keyTerminalMode)),
				Arguments: document.Value(keyTerminalArguments),
			},
		},
		isShortcutChosen: enabled == "0" || enabled == "1",
	}, nil
}

func (m manifest) write(path string) error {
	enabled := "0"
	if m.shortcut.IsEnabled {
		enabled = "1"
	}
	for _, pair := range [][2]string{
		{keyRepository, m.repository},
		{keyCommandFolder, m.commandFolder},
		{keyShortcutEnabled, enabled},
		{keyShortcutPath, m.shortcut.Path},
		{keyTerminalID, m.shortcut.Terminal.ID},
		{keyTerminalCommand, m.shortcut.Terminal.Command},
		{keyTerminalMode, string(m.shortcut.Terminal.Mode)},
		{keyTerminalArguments, m.shortcut.Terminal.Arguments},
		{keyLaunchFile, m.shortcut.LaunchFile},
		{keyVersion, m.version},
	} {
		if err := m.document.Set(pair[0], pair[1]); err != nil {
			return err
		}
	}
	return m.document.Write(path)
}
