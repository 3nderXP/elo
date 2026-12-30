package platform

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// AddCommands changes only the variable of the user, never the one of the computer.
func (Desktop) AddCommands(folder string) (isFound bool, err error) {
	err = variablesOfPerson().change(func(folders []string) []string {
		if slices.ContainsFunc(folders, isFolderCalled(folder)) {
			return folders
		}
		return append(folders, folder)
	})
	return err == nil, err
}

func (Desktop) RemoveCommands(folder string) error {
	return variablesOfPerson().change(func(folders []string) []string {
		return slices.DeleteFunc(folders, isFolderCalled(folder))
	})
}

func isFolderCalled(folder string) func(string) bool {
	return func(entry string) bool {
		expanded, err := registry.ExpandString(entry)
		return err == nil && entry != "" && strings.EqualFold(filepath.Clean(expanded), filepath.Clean(folder))
	}
}

// userVariables is the key with the variables that every new program of a user receives.
type userVariables struct {
	root registry.Key
	path string
}

const environmentKey = "Environment"

func variablesOfPerson() userVariables {
	person, isKnown := personAtComputer()
	if !windows.GetCurrentProcessToken().IsElevated() || !isKnown {
		return userVariables{root: registry.CURRENT_USER, path: environmentKey}
	}
	return userVariables{root: registry.USERS, path: person.String() + `\` + environmentKey}
}

const (
	searchPath = "Path"
	separator  = ";"
)

// change writes nothing when the folders stay the same. The type of the value stays too, because it decides
// whether Windows expands the variables in it.
func (v userVariables) change(decide func(folders []string) []string) error {
	key, _, err := registry.CreateKey(v.root, v.path, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	before, kind, err := key.GetStringValue(searchPath)
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	var folders []string
	if before != "" {
		folders = strings.Split(before, separator)
	}
	after := strings.Join(decide(folders), separator)
	if after == before {
		return nil
	}
	if err := saveSearchPath(key, kind, after); err != nil {
		return err
	}
	tellPrograms()
	return nil
}

func saveSearchPath(key registry.Key, kind uint32, folders string) error {
	switch {
	case folders == "":
		return key.DeleteValue(searchPath)
	case kind == registry.SZ:
		return key.SetStringValue(searchPath, folders)
	}
	return key.SetExpandStringValue(searchPath, folders)
}

var sendMessage = windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW")

// tellPrograms makes the menu of the system give the new variables to what it opens. Without it, that only
// happens in the next session. See
// https://learn.microsoft.com/en-us/windows/win32/procthread/environment-variables
func tellPrograms() {
	const (
		everyWindow      = 0xFFFF
		settingChanged   = 0x001A
		skipsWhatIsStuck = 0x0002
		milliseconds     = 1000
	)
	changed, err := windows.UTF16PtrFromString(environmentKey)
	if err != nil {
		return
	}
	_, _, _ = sendMessage.Call(everyWindow, settingChanged, 0, uintptr(unsafe.Pointer(changed)), skipsWhatIsStuck, milliseconds, 0)
}
