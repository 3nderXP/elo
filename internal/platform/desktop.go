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
	warpMark         = "# " + bundleMark

	bundleMarkFile = "Contents/Resources/.elo-managed"
)

// Desktop creates shortcuts in the menu of the system.
type Desktop struct {
	system   string
	getenv   func(string) string
	lookPath func(string) (string, error)
}

func NewDesktop() Desktop {
	return Desktop{system: runtime.GOOS, getenv: os.Getenv, lookPath: exec.LookPath}
}

func (d Desktop) home() string { return d.getenv("HOME") }

func (d Desktop) data() string {
	return cmp.Or(d.getenv("XDG_DATA_HOME"), filepath.Join(d.home(), ".local", "share"))
}

func (d Desktop) shortcutPath() string {
	folder := d.getenv("ELO_APPLICATIONS_DIR")
	if d.system == "darwin" {
		return filepath.Join(cmp.Or(folder, filepath.Join(d.home(), "Applications")), "Elo.app")
	}
	return filepath.Join(cmp.Or(folder, filepath.Join(d.data(), "applications")), "elo.desktop")
}

// Place refuses paths that have something that Elo did not create.
func (d Desktop) Place(terminal update.Terminal) (update.Shortcut, error) {
	placed := update.Shortcut{IsEnabled: true, Terminal: terminal, Path: d.shortcutPath()}
	if err := requireFreeOrOwn(placed.Path, isOwnShortcut); err != nil {
		return update.Shortcut{}, err
	}
	if terminal.Mode != update.WarpFile {
		return placed, nil
	}
	placed.WarpFile = filepath.Join(d.data(), "warp-terminal", "launch_configurations", "elo-cli.yaml")
	return placed, requireFreeOrOwn(placed.WarpFile, isOwnWarpFile)
}

func requireFreeOrOwn(path string, isOwn func(string) bool) error {
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) || isOwn(path) {
		return nil
	}
	return update.OccupiedPathError{Path: path}
}

func isOwnShortcut(path string) bool {
	return hasLine(path, desktopEntryMark) || hasLine(filepath.Join(path, bundleMarkFile), bundleMark)
}

func isOwnWarpFile(path string) bool { return hasLine(path, warpMark) }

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
	if shortcut.WarpFile == "" {
		return nil
	}
	return writeNew(shortcut.WarpFile, warpConfiguration(d.home(), command))
}

func (d Desktop) createShortcut(path string, installed update.Installation) error {
	if d.system == "darwin" {
		return createBundle(path, installed)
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
	if shortcut.WarpFile != "" && isOwnWarpFile(shortcut.WarpFile) {
		problems = append(problems, os.Remove(shortcut.WarpFile))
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

// warpConfiguration follows https://docs.warp.dev/terminal/sessions/launch-configurations
func warpConfiguration(home, command string) string {
	return warpMark + `
---
name: Elo CLI
windows:
  - tabs:
      - title: Elo
        layout:
          cwd: ` + quoteForYAML(home) + `
          commands:
            - exec: ` + quoteForYAML(command) + "\n"
}

func quoteForYAML(text string) string {
	return "'" + strings.ReplaceAll(text, "'", "''") + "'"
}
