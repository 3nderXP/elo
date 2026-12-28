//go:build unix

package platform

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/launcher"
)

func addEntry(t *testing.T, desktop Desktop, file, content string) string {
	t.Helper()
	path := filepath.Join(desktop.data(), "applications", file)
	if err := errors.Join(
		os.MkdirAll(filepath.Dir(path), 0o755),
		os.WriteFile(path, []byte("[Desktop Entry]\n"+content+"\n"), 0o600),
	); err != nil {
		t.Fatal(err)
	}
	return path
}

func namesOf(found []launcher.Launcher) []string {
	var names []string
	for _, one := range found {
		names = append(names, one.Name)
	}
	slices.Sort(names)
	return names
}

func TestFindsTheLaunchersOfTheMenu(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil, "legacylauncher", "prismlauncher")
	for file, content := range map[string]string{
		"legacy.desktop":   "Name=Legacy Launcher\nExec=legacylauncher",
		"official.desktop": "Name=Minecraft Launcher\nExec=minecraft-launcher",
		"hidden.desktop":   "Name=TLauncher\nExec=tlauncher\nNoDisplay=true",
		"other.desktop":    "Name=Torbrowser Launcher\nExec=torbrowser-launcher",
	} {
		addEntry(t, desktop, file, content)
	}
	found := Launchers{desktop: desktop}.Installed()
	if got := namesOf(found); !slices.Equal(got, []string{"Legacy Launcher", "Minecraft Launcher", "Prism Launcher"}) {
		t.Errorf("got %v", got)
	}
	for _, one := range found {
		if isPrism := one.Name == "Prism Launcher"; one.HasProfiles != isPrism || one.IsInMenu == isPrism {
			t.Errorf("got %+v", one)
		}
	}
}

func TestFindsLaunchersThatWereOnlyDownloaded(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil)
	translated := filepath.Join(desktop.home(), "Área de trabalho")
	put(t, filepath.Join(desktop.home(), ".config", "user-dirs.dirs"), "XDG_DESKTOP_DIR=\"$HOME/Área de trabalho\"\n", 0o600)
	put(t, filepath.Join(desktop.home(), "Downloads", "TLauncher-2.9.jar"), "", 0o600)
	put(t, filepath.Join(desktop.home(), "Downloads", "TLauncher-2.9.zip"), "", 0o600)
	put(t, filepath.Join(desktop.home(), "Downloads", "SKlauncher-installer.jar"), "", 0o600)
	put(t, filepath.Join(desktop.home(), "Downloads", "HMCL.AppImage"), "", 0o600)
	put(t, filepath.Join(translated, "Modrinth App_1.0.AppImage"), "", 0o700)
	put(t, filepath.Join(desktop.home(), "Games", "MultiMC", "MultiMC"), "", 0o700)
	put(t, filepath.Join(desktop.home(), "Games", "MultiMC", "MultiMC.cfg"), "", 0o600)
	want := []string{"Modrinth App_1.0", "MultiMC", "TLauncher-2.9"}
	if got := namesOf(Launchers{desktop: desktop}.Installed()); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func put(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(content), mode)); err != nil {
		t.Fatal(err)
	}
}

func TestExplainsWhyAFileDoesNotOpen(t *testing.T) {
	launchers := Launchers{desktop: newTestDesktop(t, "linux", nil)}
	folder := t.TempDir()
	settings, image := filepath.Join(folder, "launcher.json"), filepath.Join(folder, "TLauncher.AppImage")
	put(t, settings, "{}", 0o600)
	put(t, image, "", 0o600)
	for _, path := range []string{folder, settings} {
		if _, err := launchers.Find(path); err != error(launcher.NotProgramError{Path: path}) {
			t.Errorf("%s: got %v", path, err)
		}
	}
	if _, err := launchers.Find(image); err != error(launcher.NotExecutableError{Path: image}) {
		t.Errorf("got %v", err)
	}
}

func TestFindsALauncherByWhatPeopleType(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil, "minecraft-launcher")
	entry := addEntry(t, desktop, "legacy.desktop", "Name=Legacy Launcher\nExec=legacylauncher")
	jar := filepath.Join(t.TempDir(), "TLauncher.jar")
	if err := os.WriteFile(jar, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	launchers := Launchers{desktop: desktop}
	for text, want := range map[string]launcher.Launcher{
		"minecraft-launcher": {Name: "minecraft-launcher", Path: "/usr/bin/minecraft-launcher", Product: "Minecraft Launcher", ListsInstallations: true},
		"legacy launcher":    {Name: "Legacy Launcher", Path: entry, Product: "Legacy Launcher", StartsGame: true, IsInMenu: true},
		entry:                {Name: "Legacy Launcher", Path: entry, Product: "Legacy Launcher", StartsGame: true},
		jar:                  {Name: "TLauncher", Path: jar, Product: "TLauncher"},
	} {
		if got, err := launchers.Find(text); err != nil || got != want {
			t.Errorf("%s: got %v, %v", text, got, err)
		}
	}
	for _, text := range []string{"", "missing"} {
		_, err := launchers.Find(text)
		if _, isMissing := errors.AsType[launcher.NotFoundError](err); !isMissing {
			t.Errorf("%q: got %v, want NotFoundError", text, err)
		}
	}
}

func TestReadsTheCommandOfAnEntry(t *testing.T) {
	for line, want := range map[string][]string{
		"launcher %U": {"launcher"},
		`"/opt/my games/launcher" --new "a \"b\""`: {"/opt/my games/launcher", "--new", `a "b"`},
		"env A=1 launcher  --rate 100%%":           {"env", "A=1", "launcher", "--rate", "100%"},
		`launcher ""`:                              {"launcher", ""},
		"":                                         nil,
	} {
		if got := wordsOfExec(line); !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", line, got, want)
		}
	}
}

func TestOpensALauncherAndGoesOn(t *testing.T) {
	desktop := newTestDesktop(t, "linux", nil)
	folder := t.TempDir()
	program, mark := filepath.Join(folder, "my launcher"), filepath.Join(folder, "opened")
	script := "#!/bin/sh\necho \"$1 $PWD\" > '" + mark + "'\nsleep 3\n"
	if err := os.WriteFile(program, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	entry := addEntry(t, desktop, "mine.desktop", "Name=Mine\nPath="+folder+"\nExec=\""+program+"\" play %U")
	start := time.Now()
	if err := (Launchers{desktop: desktop}).Open(launcher.Launcher{Name: "Mine", Path: entry}); err != nil {
		t.Fatal(err)
	}
	if waited := time.Since(start); waited > 2*timeToFail {
		t.Errorf("waited %v for a program that stays open", waited)
	}
	written, _ := os.ReadFile(mark)
	if got := strings.TrimSpace(string(written)); got != "play "+folder {
		t.Errorf("got %q", got)
	}
}

func TestTellsWhenALauncherFails(t *testing.T) {
	launchers := Launchers{desktop: newTestDesktop(t, "linux", nil)}
	if err := launchers.Open(launcher.Launcher{Path: "/bin/false"}); err == nil {
		t.Error("a program that failed was taken as open")
	}
	if err := launchers.Open(launcher.Launcher{Path: "/games/TLauncher.jar"}); !errors.Is(err, launcher.JavaMissingError{}) {
		t.Errorf("got %v, want JavaMissingError", err)
	}
}
