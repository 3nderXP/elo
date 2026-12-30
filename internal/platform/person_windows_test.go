package platform

import (
	"os"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func TestUsesTheFoldersOfAnAccount(t *testing.T) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{}
	for _, name := range []string{"USERPROFILE", "HOMEDRIVE", "HOMEPATH", "APPDATA", "LOCALAPPDATA", "TEMP", "TMP"} {
		expected[name] = os.Getenv(name)
		t.Setenv(name, `X:\of another account`)
	}
	if err := useFoldersOf(user.User.Sid); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"USERPROFILE", "APPDATA", "LOCALAPPDATA"} {
		if got := os.Getenv(name); !strings.EqualFold(got, expected[name]) {
			t.Errorf("%s is %q, want %q", name, got, expected[name])
		}
	}
	for name := range expected {
		if strings.HasPrefix(os.Getenv(name), "X:") {
			t.Errorf("%s is still of another account", name)
		}
	}
}

func TestOwnFoldersStay(t *testing.T) {
	before := os.Environ()
	if err := FollowPerson(); err != nil {
		t.Fatal(err)
	}
	if after := os.Environ(); strings.Join(before, "\n") != strings.Join(after, "\n") {
		t.Errorf("the variables changed from %q to %q", before, after)
	}
}
