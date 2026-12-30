package platform

import (
	"bytes"
	"cmp"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/storage"
	"github.com/3nderXP/elo/internal/update"
)

const (
	desktopEntryMark = "X-Elo-Managed=true"
	bundleMark       = "Managed by the Elo installer."

	bundleMarkFile = "Contents/Resources/.elo-managed"
)

// Desktop creates shortcuts in the menu of the system.
type Desktop struct {
	system   string
	getenv   func(string) string
	lookPath func(string) (string, error)
	// applications is the folder of macOS for the ones of every user.
	applications string
}

func NewDesktop() Desktop {
	return Desktop{system: runtime.GOOS, getenv: os.Getenv, lookPath: exec.LookPath, applications: "/Applications"}
}

func (d Desktop) shortcutPath() string {
	folder := d.getenv("ELO_APPLICATIONS_DIR")
	switch d.system {
	case "darwin":
		return filepath.Join(cmp.Or(folder, filepath.Join(d.home(), "Applications")), "Elo.app")
	case "windows":
		return filepath.Join(cmp.Or(folder, filepath.Join(d.programData(), filepath.FromSlash(startMenu))), "Elo"+linkExtension)
	}
	return filepath.Join(cmp.Or(folder, filepath.Join(d.data(), "applications")), "elo.desktop")
}

// Place refuses paths that have something that Elo did not create.
func (d Desktop) Place(terminal update.Terminal) (update.Shortcut, error) {
	placed := update.Shortcut{IsEnabled: true, Terminal: terminal, Path: d.shortcutPath()}
	if err := requireFreeOrOwn(placed.Path, isOwnShortcut); err != nil {
		return update.Shortcut{}, err
	}
	needed, isNeeded := launchFiles[terminal.Mode]
	if !isNeeded {
		return placed, nil
	}
	placed.LaunchFile = needed.place(d)
	return placed, requireFreeOrOwn(placed.LaunchFile, isOwnLaunchFile)
}

func requireFreeOrOwn(path string, isOwn func(string) bool) error {
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) || isOwn(path) {
		return nil
	}
	return update.OccupiedPathError{Path: path}
}

func isOwnShortcut(path string) bool {
	return hasLine(path, desktopEntryMark) || hasLine(filepath.Join(path, bundleMarkFile), bundleMark) || isOwnMenuLink(path)
}

// hasLine never follows a link, because a file of Elo is never one.
func hasLine(path, wanted string) bool {
	description, err := os.Lstat(path)
	if err != nil || !description.Mode().IsRegular() {
		return false
	}
	content, err := os.ReadFile(path)
	return err == nil && slices.ContainsFunc(bytes.Split(content, []byte("\n")), func(line []byte) bool {
		return string(line) == wanted
	})
}

func (d Desktop) Create(shortcut update.Shortcut, installed update.Installation, command string) error {
	if err := d.createShortcut(shortcut.Path, installed); err != nil {
		return err
	}
	needed, isNeeded := launchFiles[shortcut.Terminal.Mode]
	if !isNeeded {
		return nil
	}
	return writeNew(shortcut.LaunchFile, needed.content(d.home(), d.commandForWarp(command)))
}

func (d Desktop) createShortcut(path string, installed update.Installation) error {
	switch d.system {
	case "darwin":
		return createBundle(path, installed)
	case "windows":
		return createMenuLink(path, installed)
	}
	if err := writeNew(path, desktopEntry(installed)); err != nil {
		return err
	}
	refreshMenu(filepath.Dir(path))
	return nil
}

func writeNew(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return errors.Join(storage.WriteFile(path, []byte(content)), os.Chmod(path, 0o644))
}

// Remove deletes only what Elo created.
func (d Desktop) Remove(shortcut update.Shortcut) error {
	var problems []error
	if shortcut.Path != "" && isOwnShortcut(shortcut.Path) {
		problems = append(problems, os.RemoveAll(shortcut.Path))
		refreshMenu(filepath.Dir(shortcut.Path))
	}
	if shortcut.LaunchFile != "" && isOwnLaunchFile(shortcut.LaunchFile) {
		problems = append(problems, os.Remove(shortcut.LaunchFile))
	}
	return errors.Join(problems...)
}

// refreshMenu only makes the change appear sooner, so it may fail.
func refreshMenu(folder string) {
	if command, err := exec.LookPath("update-desktop-database"); err == nil {
		_ = exec.Command(command, folder).Run()
	}
}

// desktopEntry follows https://specifications.freedesktop.org/desktop-entry/latest/
func desktopEntry(installed update.Installation) string {
	return strings.Join([]string{
		"[Desktop Entry]",
		"Type=Application",
		"Version=1.0",
		"Name=Elo",
		"Comment=Manage Minecraft instances",
		"Comment[pt_BR]=Gerencie instâncias do Minecraft",
		`Exec="` + quoteForEntry(installed.Program()) + `" launch`,
		"Icon=" + strings.ReplaceAll(installed.Icon(), `\`, `\\`),
		"Terminal=false",
		"Categories=Game;",
		"Keywords=Minecraft;mods;instances;",
		desktopEntryMark,
		"",
	}, "\n")
}

var entryQuotes = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", "$", `\$`, "%", "%%")

func quoteForEntry(text string) string { return entryQuotes.Replace(text) }
