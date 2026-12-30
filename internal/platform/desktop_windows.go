package platform

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/3nderXP/elo/internal/update"
)

// createMenuLink asks for the rights of an administrator each time the shortcut opens, because without
// them Windows does not let Elo make links.
func createMenuLink(path string, installed update.Installation) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// It says that this thread already had it with an error of value 1.
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil && !errors.Is(err, windows.Errno(windows.S_FALSE)) {
		return err
	}
	defer windows.CoUninitialize()

	link, err := newShellLink()
	if err != nil {
		return err
	}
	defer link.release()
	if err := errors.Join(
		link.callWithText(setPath, installed.Program()),
		link.callWithText(setArguments, "launch"),
		link.callWithText(setDescription, menuDescription),
		link.callWithText(setWorkingDirectory, os.Getenv("USERPROFILE")),
		link.callWithText(setIconLocation, installed.Icon(), 0),
		// Only the terminal that this one opens is for the user.
		link.call(setShowCommand, windows.SW_SHOWMINNOACTIVE),
	); err != nil {
		return err
	}
	return errors.Join(link.save(path), askForAdministrator(path))
}

// askForAdministrator is the choice "Run as administrator" in the properties of a shortcut: RunAsUser, in
// https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-shllink/ae350202-3ba9-4790-9e9e-98935f4ee5af
func askForAdministrator(path string) error {
	const (
		flagsAt   = 20
		runAsUser = 0x2000
	)
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(content) < flagsAt+4 {
		return io.ErrUnexpectedEOF
	}
	flags := content[flagsAt:]
	binary.LittleEndian.PutUint32(flags, binary.LittleEndian.Uint32(flags)|runAsUser)
	return os.WriteFile(path, content, 0o644)
}

// shellObject is an object of the shell of Windows. Its first field has its methods, whose positions are
// in the order of shobjidl_core.h.
type shellObject struct{ methods *[32]uintptr }

const (
	askInterface = 0
	releaseIt    = 2

	// IShellLinkW
	setDescription      = 7
	setWorkingDirectory = 9
	setArguments        = 11
	setShowCommand      = 15
	setIconLocation     = 17
	setPath             = 20

	// IPersistFile
	saveFile = 6
)

// See https://learn.microsoft.com/en-us/windows/win32/api/shobjidl_core/nn-shobjidl_core-ishelllinkw
var (
	shellLinkClass    = windows.GUID{Data1: 0x00021401, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	shellLinkID       = windows.GUID{Data1: 0x000214F9, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	persistFileID     = windows.GUID{Data1: 0x0000010B, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	createShellObject = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")
)

func newShellLink() (*shellObject, error) {
	const insideThisProcess = 1
	var link *shellObject
	result, _, _ := createShellObject.Call(uintptr(unsafe.Pointer(&shellLinkClass)), 0, insideThisProcess,
		uintptr(unsafe.Pointer(&shellLinkID)), uintptr(unsafe.Pointer(&link)))
	return link, failure(result)
}

// failure follows HRESULT, where only negative values are errors.
func failure(result uintptr) error {
	if int32(result) < 0 {
		return windows.Errno(result)
	}
	return nil
}

func (o *shellObject) call(method int, arguments ...uintptr) error {
	all := append([]uintptr{uintptr(unsafe.Pointer(o))}, arguments...)
	result, _, _ := syscall.SyscallN(o.methods[method], all...)
	return failure(result)
}

// callWithText is for the methods whose first argument is a text.
func (o *shellObject) callWithText(method int, text string, others ...uintptr) error {
	first, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return err
	}
	err = o.call(method, append([]uintptr{uintptr(unsafe.Pointer(first))}, others...)...)
	runtime.KeepAlive(first)
	return err
}

func (o *shellObject) release() {
	// It returns how many are left, and not a problem.
	_ = o.call(releaseIt)
}

// as returns the same object with other methods.
func (o *shellObject) as(wanted windows.GUID) (*shellObject, error) {
	var other *shellObject
	err := o.call(askInterface, uintptr(unsafe.Pointer(&wanted)), uintptr(unsafe.Pointer(&other)))
	runtime.KeepAlive(&wanted)
	return other, err
}

func (o *shellObject) save(path string) error {
	const remembersPath = 1
	link, err := o.as(persistFileID)
	if err != nil {
		return err
	}
	defer link.release()
	return link.callWithText(saveFile, path, remembersPath)
}
