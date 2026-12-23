package platform

import (
	"os"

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
