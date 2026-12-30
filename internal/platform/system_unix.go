//go:build unix

package platform

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

const (
	// errOtherDisk is what a rename returns when the destination is on another disk.
	errOtherDisk = syscall.EXDEV
	errLocked    = syscall.EWOULDBLOCK
)

// isForbidden and isInUse are only for Windows. Here a disk without links has its own error, and an
// open file can move.
func isForbidden(error) bool { return false }
func isInUse(error) bool     { return false }

// CheckUnused has nothing to check, because an open file can move.
func (Files) CheckUnused(string) error { return nil }

func lockFile(file *os.File) error {
	return syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

// syncDirectory makes sure that new names in a directory are on the disk.
func syncDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}
	err = directory.Sync()
	// Some network and FUSE disks cannot do it.
	if errors.Is(err, syscall.EINVAL) || errors.Is(err, errors.ErrUnsupported) {
		err = nil
	}
	return errors.Join(err, directory.Close())
}

// SystemLanguage is empty because the environment has the language.
func SystemLanguage() string { return "" }

// InstallationFolder is empty because install.sh chooses it.
func InstallationFolder() string { return "" }

func detach(command *exec.Cmd) { command.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

// handOver ends this program and starts another one, which gets its window.
func handOver(program string, arguments ...string) error { return Become(program, arguments...) }

// Become puts another program in the place of this one.
func Become(program string, arguments ...string) error {
	return syscall.Exec(program, append([]string{program}, arguments...), os.Environ())
}
