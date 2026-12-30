package platform

import (
	"errors"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"

	"github.com/3nderXP/elo/internal/launcher"
)

// dropRights makes a program start as a child of the desktop, which has the rights of the person and
// not the ones of an administrator. The browser and the game never need them.
func dropRights(command *exec.Cmd) (done func(), err error) {
	if !windows.GetCurrentProcessToken().IsElevated() {
		return func() {}, nil
	}
	desktop, err := openDesktop()
	if err != nil {
		return nil, launcher.RightsKeptError{Cause: err}
	}
	command.SysProcAttr.ParentProcess = syscall.Handle(desktop)
	return func() { _ = windows.CloseHandle(desktop) }, nil
}

var errNoDesktop = errors.New("the desktop of Windows is not open")

// openDesktop follows https://devblogs.microsoft.com/oldnewthing/20190425-00/?p=102443
func openDesktop() (windows.Handle, error) {
	var process uint32
	if _, err := windows.GetWindowThreadProcessId(windows.GetShellWindow(), &process); err != nil || process == 0 {
		return 0, errNoDesktop
	}
	const wanted = windows.PROCESS_CREATE_PROCESS | windows.PROCESS_DUP_HANDLE
	desktop, err := windows.OpenProcess(wanted, false, process)
	if !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return desktop, err
	}
	// It belongs to another account when somebody without rights opened Elo as administrator.
	if err := allowOtherAccounts(); err != nil {
		return 0, err
	}
	return windows.OpenProcess(wanted, false, process)
}

// allowOtherAccounts turns on a right that administrators have, and that starts turned off.
func allowOtherAccounts() error {
	name, err := windows.UTF16PtrFromString("SeDebugPrivilege")
	if err != nil {
		return err
	}
	change := windows.Tokenprivileges{PrivilegeCount: 1}
	change.Privileges[0].Attributes = windows.SE_PRIVILEGE_ENABLED
	if err := windows.LookupPrivilegeValue(nil, name, &change.Privileges[0].Luid); err != nil {
		return err
	}
	var mine windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &mine); err != nil {
		return err
	}
	defer mine.Close()
	return windows.AdjustTokenPrivileges(mine, false, &change, 0, nil, nil)
}
