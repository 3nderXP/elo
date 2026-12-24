package platform

import (
	"os"
	"os/exec"

	"golang.org/x/sys/windows"
)

const (
	// errOtherDisk is what a rename returns when the destination is on another disk.
	errOtherDisk = windows.ERROR_NOT_SAME_DEVICE
	errLocked    = windows.ERROR_LOCK_VIOLATION
)

func lockFile(file *os.File) error {
	const flags = windows.LOCKFILE_EXCLUSIVE_LOCK | windows.LOCKFILE_FAIL_IMMEDIATELY
	return windows.LockFileEx(windows.Handle(file.Fd()), flags, 0, 1, 0, &windows.Overlapped{})
}

// syncDirectory does nothing: Windows cannot sync a directory.
func syncDirectory(string) error {
	return nil
}

// CanInstall tells whether Elo knows how to install itself here.
const CanInstall = false

// Become runs another program and ends with it, because Windows cannot replace a process.
func Become(program string, arguments ...string) error {
	command := exec.Command(program, arguments...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	return command.Run()
}
