package update

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"

	"github.com/3nderXP/elo/internal/storage"
)

// ProgramName is the executable.
const ProgramName = "elo.exe"

const (
	trialName = "elo.cmd"

	// trialProgram leaves a file, and waits so that the window stays open.
	trialProgram = "@echo off\r\n" +
		"chcp 65001 >nul\r\n" +
		"type nul >\"%~dp0" + openedFile + "\"\r\n" +
		"type \"%~dp0" + wordsFile + "\"\r\n" +
		"pause >nul\r\n"
)

// There are no links, because Windows lets only some users make them. The program in use is always in
// the same folder, where the commands are, and the one before it goes to another:
//
//	install.conf
//	elo.ico
//	bin\elo.exe
//	releases\<id>\elo.exe
//
// Windows does not let anybody replace or delete a program that is running, but it can be renamed.

// Program is the path of the program in use, whichever it is.
func (i Installation) Program() string { return filepath.Join(i.root, "bin", ProgramName) }

// Icon is the image of the shortcut.
func (i Installation) Icon() string { return filepath.Join(i.root, "elo.ico") }

// Locate finds the installation that a running program belongs to.
func Locate(executable string) (Installation, error) {
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return Installation{}, err
	}
	found := Installation{root: filepath.Dir(filepath.Dir(resolved))}
	if !strings.EqualFold(resolved, found.Program()) || !found.isInstalled() {
		return Installation{}, NotInstalledError{}
	}
	return found, nil
}

func (i Installation) isInstalled() bool {
	_, err := os.Stat(i.manifestFile())
	return err == nil
}

// commandFolder ignores what was requested, because the program in use is itself the command.
func (i Installation) commandFolder(string) (string, error) { return filepath.Dir(i.Program()), nil }

func (i Installation) requireFree(string) error {
	_, err := os.Lstat(i.Program())
	if err == nil && !i.isInstalled() {
		return OccupiedPathError{Path: i.Program()}
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (s Setup) putInUse() (clean func() error, err error) {
	release, fresh := s.newRelease(), s.installation.Program()+".new"
	if err := s.prepare(fresh); err != nil {
		return nil, errors.Join(err, os.RemoveAll(fresh))
	}
	if err := s.activate(fresh, filepath.Join(release, ProgramName)); err != nil {
		return nil, errors.Join(err, os.RemoveAll(fresh), os.RemoveAll(release))
	}
	return func() error {
		s.installation.prune(release)
		return nil
	}, nil
}

func (s Setup) prepare(fresh string) error {
	if err := errors.Join(os.MkdirAll(filepath.Dir(fresh), 0o755), os.RemoveAll(fresh)); err != nil {
		return err
	}
	return errors.Join(copyProgram(s.installer.Program, fresh), storage.WriteFile(s.installation.Icon(), s.installer.Icon))
}

// activate undoes its steps when one of them fails.
func (s Setup) activate(fresh, previous string) error {
	manifestFile, program := s.installation.manifestFile(), s.installation.Program()
	restoreManifest, err := storage.Snapshot(manifestFile)
	if err != nil {
		return err
	}
	if err := s.next.write(manifestFile); err != nil {
		return errors.Join(err, restoreManifest())
	}
	if err := setAside(program, previous); err != nil {
		return errors.Join(err, restoreManifest())
	}
	if err := rename(fresh, program); err != nil {
		return errors.Join(err, restoreManifest(), setAside(previous, program))
	}
	return nil
}

// setAside does nothing when there is no program, as in the first installation.
func setAside(program, destination string) error {
	if _, err := os.Lstat(program); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return errors.Join(os.MkdirAll(filepath.Dir(destination), 0o755), rename(program, destination))
}

const (
	triesToRename    = 20
	timeBetweenTries = 100 * time.Millisecond
)

// rename tries again, because an antivirus reads a new program for a moment and holds it.
func rename(source, destination string) (err error) {
	for range triesToRename {
		if err = os.Rename(source, destination); err == nil || errors.Is(err, fs.ErrNotExist) {
			return err
		}
		time.Sleep(timeBetweenTries)
	}
	return err
}

// prune keeps the previous program, whatever it does not recognize, and what is still running, which goes
// away in the next update.
func (i Installation) prune(previous string) {
	entries, _ := os.ReadDir(i.releases())
	for _, entry := range entries {
		if entry.Name() != filepath.Base(previous) && releaseName.MatchString(entry.Name()) {
			_ = os.RemoveAll(filepath.Join(i.releases(), entry.Name()))
		}
	}
}

// owns tells whether a command is the program in use. One path may be written in more than one way, such as
// C:\Users\RUNNER~1.
func (i Installation) owns(command string) bool {
	program, problem := os.Stat(i.Program())
	found, err := os.Stat(command)
	return errors.Join(problem, err) == nil && os.SameFile(program, found) && i.isInstalled()
}

func (i Installation) remove(command string) error {
	programs, err := filepath.Glob(filepath.Join(i.releases(), "*", ProgramName))
	if err != nil {
		return err
	}
	for _, program := range append(programs, command) {
		if err := removeProgram(program); err != nil {
			return err
		}
		wasEmpty(filepath.Dir(program))
	}
	if err := removeAll([]string{i.Icon(), i.noticeFile(), i.manifestFile()}); err != nil {
		return err
	}
	wasEmpty(i.releases())
	return nil
}

// removeProgram takes a program that is running out of the way, because it is probably the one that is
// removing itself.
func removeProgram(path string) error {
	err := os.Remove(path)
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	aside := filepath.Join(os.TempDir(), fmt.Sprintf("elo-removed-%d-%s", os.Getpid(), filepath.Base(filepath.Dir(path))+".exe"))
	if err := os.Rename(path, aside); err != nil {
		return err
	}
	deleteAtNextStart(aside)
	return nil
}

// deleteAtNextStart only works for administrators. For the others, Windows itself cleans the temporary
// folder.
func deleteAtNextStart(path string) {
	if name, err := windows.UTF16PtrFromString(path); err == nil {
		_ = windows.MoveFileEx(name, nil, windows.MOVEFILE_DELAY_UNTIL_REBOOT)
	}
}
