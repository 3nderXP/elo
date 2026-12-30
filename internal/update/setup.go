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
	Command string
	// IsCommandFound is false where the user has to tell the terminals about the folder of the command.
	IsCommandFound bool
	Shortcut       Shortcut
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
	setup := Setup{installer: i, installation: Installation{root: root}}
	commandFolder, err := setup.installation.commandFolder(request.CommandFolder)
	if err != nil {
		return Setup{}, err
	}
	saved, err := setup.installation.readManifest()
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Setup{}, err
	}
	if err := setup.installation.requireFree(commandFolder); err != nil {
		return Setup{}, err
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
		if s.installer.Desktop.Has(saved.shortcut.Terminal) {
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

// Apply installs the program and then puts it in use. When it fails, the previous one stays in use.
func (s Setup) Apply() (Installed, error) {
	clean, err := s.putInUse()
	if err != nil {
		return Installed{}, err
	}
	desktop, command := s.installer.Desktop, filepath.Join(s.next.commandFolder, ProgramName)
	isFound, commandProblem := desktop.AddCommands(s.next.commandFolder)
	return Installed{
		Command:         command,
		IsCommandFound:  isFound,
		Shortcut:        s.next.shortcut,
		ShortcutProblem: errors.Join(s.replaceShortcut(command), commandProblem, clean()),
	}, nil
}

// newRelease is a folder that no other installation uses.
func (s Setup) newRelease() string {
	return filepath.Join(s.installation.releases(), fmt.Sprintf("%s-%d", s.installer.Now().UTC().Format("20060102150405"), os.Getpid()))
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

func (s Setup) replaceShortcut(command string) error {
	desktop, next := s.installer.Desktop, s.next.shortcut
	abandoned := s.previous
	if abandoned.Path == next.Path {
		abandoned.Path = ""
	}
	if abandoned.LaunchFile == next.LaunchFile {
		abandoned.LaunchFile = ""
	}
	err := desktop.Remove(abandoned)
	if !next.IsEnabled {
		return err
	}
	return errors.Join(err, desktop.Create(next, s.installation, command))
}
