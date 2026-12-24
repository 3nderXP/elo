package update

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/3nderXP/elo/internal/storage"
)

const (
	iconFile     = "assets/branding/shortcut-icon.png"
	launcherFile = "lib/launcher.sh"

	// launcher is what the shortcuts of the Bash version run.
	launcher = `#!/usr/bin/env bash
exec "$(dirname -- "$0")/../elo" launch
`
)

var repositoryFormat = regexp.MustCompile("^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$")

// Request is what the installer asks for.
type Request struct {
	Root          string
	CommandFolder string
	Repository    string
	Version       string

	// Terminal is a command, or empty to keep the last choice.
	Terminal string
	// AsksAgain ignores the last choice of a terminal.
	AsksAgain       bool
	WithoutShortcut bool
}

// Installer puts a program in use.
type Installer struct {
	// Program is the executable that is installed: usually the one that is running.
	Program string
	Icon    []byte
	Desktop Desktop
	Now     func() time.Time
}

// Setup is a checked installation.
type Setup struct {
	installer    Installer
	installation Installation
	next         manifest
	previous     Shortcut
	// Terminals has what the user can choose, when there is a choice to make.
	Terminals     []Terminal
	NeedsTerminal bool
}

// Installed tells what a setup did.
type Installed struct {
	Program  string
	Command  string
	Shortcut Shortcut
	// ShortcutProblem does not undo the installation, which works without a shortcut.
	ShortcutProblem error
}

func (i Installer) Plan(request Request) (Setup, error) {
	if !repositoryFormat.MatchString(request.Repository) {
		return Setup{}, InvalidRepositoryError{Text: request.Repository}
	}
	root, err := filepath.Abs(request.Root)
	if err != nil {
		return Setup{}, err
	}
	commandFolder, err := filepath.Abs(request.CommandFolder)
	if err != nil {
		return Setup{}, err
	}
	setup := Setup{installer: i, installation: Installation{root: root}}
	saved, err := setup.installation.readManifest()
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Setup{}, err
	}
	for _, link := range []string{setup.installation.current(), filepath.Join(commandFolder, ProgramName)} {
		if err := requireLinkOrNothing(link); err != nil {
			return Setup{}, err
		}
	}
	setup.previous = saved.shortcut
	setup.next = saved
	setup.next.repository, setup.next.commandFolder, setup.next.version = request.Repository, commandFolder, request.Version
	return setup, setup.chooseShortcut(request, saved)
}

func (s *Setup) chooseShortcut(request Request, saved manifest) error {
	if request.WithoutShortcut {
		return s.UseTerminal(Terminal{})
	}
	if request.Terminal != "" {
		return s.UseCommand(request.Terminal)
	}
	if !request.AsksAgain && saved.isShortcutChosen {
		if !saved.shortcut.IsEnabled {
			return s.UseTerminal(Terminal{})
		}
		if _, exists := s.installer.Desktop.FindTerminal(saved.shortcut.Terminal.Command); exists {
			return s.UseTerminal(saved.shortcut.Terminal)
		}
	}
	s.NeedsTerminal, s.Terminals = true, s.installer.Desktop.Terminals()
	return nil
}

// UseCommand chooses a terminal by its command.
func (s *Setup) UseCommand(command string) error {
	found, exists := s.installer.Desktop.FindTerminal(command)
	if !exists {
		return TerminalNotFoundError{Command: command}
	}
	return s.UseTerminal(found)
}

// UseTerminal chooses the terminal of the shortcut. Without one there is no shortcut.
func (s *Setup) UseTerminal(chosen Terminal) error {
	s.next.shortcut = Shortcut{}
	if chosen.Command == "" {
		return nil
	}
	placed, err := s.installer.Desktop.Place(chosen)
	s.next.shortcut = placed
	return err
}

// Apply installs the program beside the others and then switches to it. When it fails,
// the previous release stays in use.
func (s Setup) Apply() (Installed, error) {
	release := filepath.Join(s.installation.releases(), fmt.Sprintf("%s-%d", s.installer.Now().UTC().Format("20060102150405"), os.Getpid()))
	if err := s.installer.fill(release); err != nil {
		return Installed{}, errors.Join(err, os.RemoveAll(release))
	}
	previous, _ := os.Readlink(s.installation.current())
	command := filepath.Join(s.next.commandFolder, ProgramName)
	if err := s.activate(release, previous, command); err != nil {
		return Installed{}, errors.Join(err, os.RemoveAll(release))
	}
	return Installed{
		Program:         release,
		Command:         command,
		Shortcut:        s.next.shortcut,
		ShortcutProblem: errors.Join(s.replaceShortcut(command), s.installation.prune(release, previous), s.installation.dropGum(s.next.commandFolder)),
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

func copyProgram(source, destination string) error {
	reader, err := os.Open(source)
	if err != nil {
		return err
	}
	defer reader.Close()
	writer, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(writer, reader)
	return errors.Join(err, writer.Sync(), writer.Close())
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

func (s Setup) replaceShortcut(command string) error {
	desktop, next := s.installer.Desktop, s.next.shortcut
	abandoned := s.previous
	if abandoned.Path == next.Path {
		abandoned.Path = ""
	}
	if abandoned.WarpFile == next.WarpFile {
		abandoned.WarpFile = ""
	}
	err := desktop.Remove(abandoned)
	if !next.IsEnabled {
		return err
	}
	return errors.Join(err, desktop.Create(next, s.installation, command))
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

// dropGum deletes what only the Bash version uses, once none of its releases is left to go
// back to.
func (i Installation) dropGum(commandFolder string) error {
	interfaces, err := filepath.Glob(filepath.Join(i.releases(), "*", bashInterfaceFile))
	if err != nil || len(interfaces) > 0 {
		return err
	}
	tools, err := i.gum()
	if err != nil || len(tools) == 0 {
		return err
	}
	if err := i.preserveGum(commandFolder); err != nil {
		return err
	}
	if err := removeAll(tools); err != nil {
		return err
	}
	wasEmpty(i.tools())
	return nil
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
