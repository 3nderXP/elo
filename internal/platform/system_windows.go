package platform

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

const (
	// errOtherDisk is what a rename returns when the destination is on another disk.
	errOtherDisk = windows.ERROR_NOT_SAME_DEVICE
	errLocked    = windows.ERROR_LOCK_VIOLATION
)

// isForbidden is true for who is not an administrator, outside of Developer Mode.
func isForbidden(err error) bool { return errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD) }

func isInUse(err error) bool { return errors.Is(err, windows.ERROR_SHARING_VIOLATION) }

func lockFile(file *os.File) error {
	const flags = windows.LOCKFILE_EXCLUSIVE_LOCK | windows.LOCKFILE_FAIL_IMMEDIATELY
	return windows.LockFileEx(windows.Handle(file.Fd()), flags, 0, 1, 0, &windows.Overlapped{})
}

// syncDirectory does nothing: Windows cannot sync a directory.
func syncDirectory(string) error {
	return nil
}

// SystemLanguage returns the language that the user prefers, such as "pt-BR".
func SystemLanguage() string {
	languages, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil || len(languages) == 0 {
		return ""
	}
	return languages[0]
}

// InstallationFolder is where Windows keeps the programs of one user.
func InstallationFolder() string {
	folder := os.Getenv("LOCALAPPDATA")
	if folder == "" {
		return ""
	}
	return filepath.Join(folder, "Programs", "elo")
}

// detach leaves out the console, because a program in it ends when its window closes.
func detach(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.DETACHED_PROCESS}
}

// handOver leaves another program running, because the console of a shortcut would stay open while this
// one waits.
func handOver(program string, arguments ...string) error {
	return QuietPrograms{}.Leave(program, arguments...)
}

// Become runs another program and ends with it, because Windows cannot replace a process.
func Become(program string, arguments ...string) error {
	command := exec.Command(program, arguments...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	return command.Run()
}
