//go:build unix

package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/3nderXP/elo/internal/launcher"
)

// withFlatpak has a program in the place of Flatpak, which writes how it was called. It lets the
// launcher see a folder only after the permission.
func withFlatpak(t *testing.T) (launchers Launchers, calls func() string) {
	t.Helper()
	folder := t.TempDir()
	program, record, allowed := filepath.Join(folder, "flatpak"), filepath.Join(folder, "calls"), filepath.Join(folder, "allowed")
	put(t, program, "#!/bin/sh\necho \"$@\" >> '"+record+"'\ncase $1 in\noverride) touch '"+allowed+"' ;;\nrun) test ! -e '"+allowed+"' ;;\nesac\n", 0o755)
	desktop := newTestDesktop(t, "linux", nil)
	desktop.lookPath = func(command string) (string, error) {
		if command != "flatpak" {
			return "", os.ErrNotExist
		}
		return program, nil
	}
	return Launchers{desktop: desktop}, func() string {
		written, _ := os.ReadFile(record)
		return strings.TrimSpace(string(written))
	}
}

func TestLetsALauncherOfFlatpakSeeTheInstances(t *testing.T) {
	launchers, calls := withFlatpak(t)
	entry := addEntry(t, launchers.desktop, "prism.desktop", "Name=Prism Launcher\nExec=/usr/bin/flatpak run org.prismlauncher.PrismLauncher\nX-Flatpak=org.prismlauncher.PrismLauncher")
	prism, err := launchers.Find("prism launcher")
	if err != nil || prism.Path != entry || prism.Flatpak != "org.prismlauncher.PrismLauncher" {
		t.Fatalf("got %+v, %v", prism, err)
	}
	missing := launchers.MissingPermission(prism, "/my games/instances")
	if want := "flatpak override --user '--filesystem=/my games/instances' org.prismlauncher.PrismLauncher"; missing.Command != want {
		t.Fatalf("got %q, want %q", missing.Command, want)
	}
	if strings.Contains(calls(), "override") {
		t.Fatal("the permission changed before the answer of the user")
	}
	if err := launchers.Grant(missing); err != nil {
		t.Fatal(err)
	}
	if launchers.MissingPermission(prism, "/my games/instances").IsMissing() {
		t.Error("the launcher still does not see the instances")
	}
	if want := "override --user --filesystem=/my games/instances org.prismlauncher.PrismLauncher"; !strings.Contains(calls(), want) {
		t.Errorf("%q is not in %q", want, calls())
	}
}

func TestLooksForWhatIsInsideOfTheFolder(t *testing.T) {
	launchers, calls := withFlatpak(t)
	folder := t.TempDir()
	put(t, filepath.Join(folder, "mine", "mods", "one.jar"), "", 0o600)
	launchers.MissingPermission(launcher.Launcher{Name: "Mine", Flatpak: "org.example.Mine"}, folder)
	if want := "! -w " + filepath.Join(folder, "mine"); !strings.HasSuffix(calls(), want) {
		t.Errorf("%q does not end with %q, and an empty folder of the sandbox would count", calls(), want)
	}
}

func TestAsksForNoPermissionWithoutBeingSure(t *testing.T) {
	launchers, calls := withFlatpak(t)
	if launchers.MissingPermission(launcher.Launcher{Name: "Mine"}, "/instances").IsMissing() || calls() != "" {
		t.Error("a program that is not from Flatpak was asked")
	}
	launchers.desktop.lookPath = func(string) (string, error) { return "", errors.New("not found") }
	if launchers.MissingPermission(launcher.Launcher{Name: "Mine", Flatpak: "org.example.Mine"}, "/instances").IsMissing() {
		t.Error("a permission was asked without an answer from Flatpak")
	}
}
