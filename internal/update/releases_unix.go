//go:build unix

package update

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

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

const (
	iconFile     = "assets/branding/shortcut-icon.png"
	launcherFile = "lib/launcher.sh"

	// launcher is what the shortcuts of the Bash version run.
	launcher = `#!/usr/bin/env bash
exec "$(dirname -- "$0")/../elo" launch
`
)

const (
	trialName = ProgramName

	// trialProgram leaves a file only when a person can see it, and waits so that the window
	// stays open.
	trialProgram = `#!/bin/sh
here="$(dirname "$0")"
[ -t 1 ] || exit 1
: >"$here/` + openedFile + `"
cat "$here/` + wordsFile + `"
read -r answer
`
)

// The releases are side by side, with one of them in use:
//
//	install.conf
//	current -> releases/<id>
//	releases/<id>/elo
//
// The Bash version uses the same folder, so each version can replace the other.

func (i Installation) current() string { return filepath.Join(i.root, "current") }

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

func (Installation) commandFolder(requested string) (string, error) { return filepath.Abs(requested) }

func (i Installation) requireFree(commandFolder string) error {
	return errors.Join(requireLinkOrNothing(i.current()), requireLinkOrNothing(filepath.Join(commandFolder, ProgramName)))
}

func requireLinkOrNothing(path string) error {
	description, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if description.Mode().Type() != fs.ModeSymlink {
		return OccupiedPathError{Path: path}
	}
	return nil
}

func (s Setup) putInUse() (clean func() error, err error) {
	release := s.newRelease()
	if err := s.installer.fill(release); err != nil {
		return nil, errors.Join(err, os.RemoveAll(release))
	}
	previous, _ := os.Readlink(s.installation.current())
	if err := s.activate(release, previous, filepath.Join(s.next.commandFolder, ProgramName)); err != nil {
		return nil, errors.Join(err, os.RemoveAll(release))
	}
	return func() error {
		return errors.Join(s.installation.prune(release, previous), s.installation.dropGum(s.next.commandFolder))
	}, nil
}

func (i Installer) fill(release string) error {
	for _, file := range []string{iconFile, launcherFile} {
		if err := os.MkdirAll(filepath.Join(release, filepath.Dir(file)), 0o755); err != nil {
			return err
		}
	}
	return errors.Join(
		copyProgram(i.Program, filepath.Join(release, ProgramName)),
		os.WriteFile(filepath.Join(release, iconFile), i.Icon, 0o644),
		os.WriteFile(filepath.Join(release, launcherFile), []byte(launcher), 0o755),
		os.Symlink(ProgramName, filepath.Join(release, legacyProgramName)),
	)
}

// activate undoes its steps when one of them fails.
func (s Setup) activate(release, previous, command string) error {
	restoreManifest, err := storage.Snapshot(s.installation.manifestFile())
	if err != nil {
		return err
	}
	if err := s.next.write(s.installation.manifestFile()); err != nil {
		return errors.Join(err, restoreManifest())
	}
	if err := replaceLink(release, s.installation.current()); err != nil {
		return errors.Join(err, restoreManifest())
	}
	if err := errors.Join(os.MkdirAll(filepath.Dir(command), 0o755), replaceLink(s.installation.Program(), command)); err != nil {
		return errors.Join(err, restoreManifest(), s.restoreCurrent(previous))
	}
	return nil
}

func (s Setup) restoreCurrent(previous string) error {
	if previous == "" {
		return os.Remove(s.installation.current())
	}
	return replaceLink(previous, s.installation.current())
}

// replaceLink never leaves a moment without the link, because another terminal may start
// Elo at any time.
func replaceLink(target, path string) error {
	temporary := fmt.Sprintf("%s.new-%d", path, os.Getpid())
	if err := os.Remove(temporary); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.Symlink(target, temporary); err != nil {
		return err
	}
	if err := os.Rename(temporary, path); err != nil {
		return errors.Join(err, os.Remove(temporary))
	}
	return nil
}

// prune keeps the release in use and the previous one, and whatever it does not
// recognize.
func (i Installation) prune(active, previous string) error {
	entries, err := os.ReadDir(i.releases())
	if err != nil {
		return err
	}
	var problems []error
	for _, entry := range entries {
		path := filepath.Join(i.releases(), entry.Name())
		if entry.Name() != filepath.Base(active) && entry.Name() != filepath.Base(previous) && isRelease(path) {
			problems = append(problems, os.RemoveAll(path))
		}
	}
	return errors.Join(problems...)
}

// isRelease recognizes what an installer created, of either version of Elo.
func isRelease(path string) bool {
	description, err := os.Lstat(path)
	if err != nil || !description.IsDir() || !releaseName.MatchString(filepath.Base(path)) {
		return false
	}
	_, err = os.Lstat(filepath.Join(path, legacyProgramName))
	return err == nil
}

// owns tells whether a command is a link to the release in use.
func (i Installation) owns(command string) bool {
	if _, err := os.Readlink(command); err != nil {
		return false
	}
	program, err := filepath.EvalSymlinks(i.Program())
	if err != nil {
		return false
	}
	target, err := filepath.EvalSymlinks(command)
	return err == nil && target == program
}

func (i Installation) remove(command string) error {
	if err := errors.Join(i.preserveGum(filepath.Dir(command)), os.Remove(command)); err != nil {
		return err
	}
	entries, err := os.ReadDir(i.releases())
	if err != nil {
		return err
	}
	owned := []string{i.current(), i.manifestFile(), i.noticeFile()}
	for _, entry := range entries {
		if path := filepath.Join(i.releases(), entry.Name()); isRelease(path) {
			owned = append(owned, path)
		}
	}
	tools, err := i.gum()
	if err != nil {
		return err
	}
	if err := removeAll(append(owned, tools...)); err != nil {
		return err
	}
	wasEmpty(i.releases())
	wasEmpty(i.tools())
	return nil
}
