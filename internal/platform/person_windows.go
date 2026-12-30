package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// FollowPerson uses the folders of who is at the computer. When somebody without rights opens Elo as
// administrator, Windows asks for the password of another account and runs Elo as that account, which
// has another .minecraft.
func FollowPerson() error {
	mine := windows.GetCurrentProcessToken()
	if !mine.IsElevated() {
		return nil
	}
	user, err := mine.GetTokenUser()
	if err != nil {
		return err
	}
	person, isKnown := personAtComputer()
	if !isKnown || person.Equals(user.User.Sid) {
		return nil
	}
	if err := useFoldersOf(person); err != nil {
		return fmt.Errorf("cannot find the folders of the person at the computer: %w", err)
	}
	return nil
}

// personAtComputer is not known where nobody is, such as over SSH.
func personAtComputer() (person *windows.SID, isKnown bool) {
	name, domain := sessionInformation(sessionUserName), sessionInformation(sessionDomainName)
	if name == "" {
		return nil, false
	}
	person, _, _, err := windows.LookupSID("", domain+`\`+name)
	return person, err == nil
}

// sessionFact is one of WTS_INFO_CLASS, in
// https://learn.microsoft.com/en-us/windows/win32/api/wtsapi32/ne-wtsapi32-wts_info_class
type sessionFact uint32

const (
	sessionUserName   sessionFact = 5
	sessionDomainName sessionFact = 7
)

var querySession = windows.NewLazySystemDLL("wtsapi32.dll").NewProc("WTSQuerySessionInformationW")

// sessionInformation is empty when Windows does not tell.
func sessionInformation(wanted sessionFact) string {
	const thisServer, thisSession = 0, 0xFFFFFFFF
	var text *uint16
	var size uint32
	isFound, _, _ := querySession.Call(thisServer, thisSession, uintptr(wanted),
		uintptr(unsafe.Pointer(&text)), uintptr(unsafe.Pointer(&size)))
	if isFound == 0 || text == nil {
		return ""
	}
	defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(text)))
	return windows.UTF16PtrToString(text)
}

// useFoldersOf changes the variables that say where the folders of an account are.
func useFoldersOf(person *windows.SID) error {
	profile, err := registryText(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList\`+person.String(), "ProfileImagePath")
	if err != nil {
		return err
	}
	disk := filepath.VolumeName(profile)
	// The values of the others start with this one.
	if err := setVariables(map[string]string{"USERPROFILE": profile, "HOMEDRIVE": disk, "HOMEPATH": profile[len(disk):]}); err != nil {
		return err
	}
	roaming, err := folderOf(person, "AppData", filepath.Join(profile, "AppData", "Roaming"))
	if err != nil {
		return err
	}
	local, err := folderOf(person, "Local AppData", filepath.Join(profile, "AppData", "Local"))
	if err != nil {
		return err
	}
	// The launchers that Elo opens as this person could not write in the temporary folder of another one.
	temporary := filepath.Join(local, "Temp")
	return setVariables(map[string]string{"APPDATA": roaming, "LOCALAPPDATA": local, "TEMP": temporary, "TMP": temporary})
}

// folderOf knows a folder that the person moved.
func folderOf(person *windows.SID, name, usual string) (string, error) {
	moved, err := registryText(registry.USERS,
		person.String()+`\Software\Microsoft\Windows\CurrentVersion\Explorer\User Shell Folders`, name)
	if errors.Is(err, registry.ErrNotExist) {
		return usual, nil
	}
	return moved, err
}

func registryText(root registry.Key, path, name string) (string, error) {
	key, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return "", err
	}
	defer key.Close()
	text, kind, err := key.GetStringValue(name)
	if err != nil || kind != registry.EXPAND_SZ {
		return text, err
	}
	return registry.ExpandString(text)
}

func setVariables(values map[string]string) error {
	var problems []error
	for name, value := range values {
		problems = append(problems, os.Setenv(name, value))
	}
	return errors.Join(problems...)
}
