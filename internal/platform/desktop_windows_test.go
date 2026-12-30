package platform

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/sys/windows/registry"

	"github.com/3nderXP/elo/internal/update"
)

// installedElo has an accent and spaces in its path.
func installedElo(t *testing.T) update.Installation {
	t.Helper()
	root := filepath.Join(t.TempDir(), "José & Ana", "elo")
	program := filepath.Join(root, "bin", update.ProgramName)
	if err := errors.Join(
		os.MkdirAll(filepath.Dir(program), 0o755),
		os.WriteFile(program, nil, 0o755),
		os.WriteFile(filepath.Join(root, "install.conf"), nil, 0o600),
	); err != nil {
		t.Fatal(err)
	}
	found, err := update.Locate(program)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func desktopWith(t *testing.T) (desktop Desktop, menu string) {
	t.Helper()
	menu = filepath.Join(t.TempDir(), "Menu Iniciar")
	t.Setenv("ELO_APPLICATIONS_DIR", menu)
	return NewDesktop(), menu
}

func TestShortcutOfTheStartMenu(t *testing.T) {
	desktop, menu := desktopWith(t)
	terminal, exists := desktop.FindTerminal("cmd")
	if !exists || terminal.ID != commandPrompt {
		t.Fatalf("got %+v", terminal)
	}
	placed, err := desktop.Place(terminal)
	if err != nil || placed.Path != filepath.Join(menu, "Elo.lnk") {
		t.Fatalf("got %+v, %v", placed, err)
	}
	// The second time, it replaces its own.
	for range 2 {
		if err := desktop.Create(placed, installedElo(t), ""); err != nil {
			t.Fatal(err)
		}
	}
	content, err := os.ReadFile(placed.Path)
	const flags, runsAsAdministrator = 20, 0x20
	if err != nil || len(content) < flags+4 || content[flags+1]&runsAsAdministrator == 0 {
		t.Errorf("it does not ask for the rights of an administrator: %v", err)
	}
	if err := desktop.Remove(placed); err != nil || pathExists(placed.Path) {
		t.Errorf("it is still there: %v", err)
	}
}

func TestShortcutOfAnotherProgramStays(t *testing.T) {
	desktop, menu := desktopWith(t)
	other := filepath.Join(menu, "Elo.lnk")
	if err := errors.Join(os.MkdirAll(menu, 0o755), os.WriteFile(other, []byte("another Elo"), 0o600)); err != nil {
		t.Fatal(err)
	}
	if _, err := desktop.Place(update.Terminal{ID: commandPrompt}); !errors.As(err, new(update.OccupiedPathError)) {
		t.Errorf("got %v", err)
	}
	if err := desktop.Remove(update.Shortcut{Path: other}); err != nil || !pathExists(other) {
		t.Errorf("it is gone: %v", err)
	}
}

func pathExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// newVariables is a key of the test, so the variables of who runs it never change.
func newVariables(t *testing.T, path string, save func(registry.Key, string, string) error) userVariables {
	t.Helper()
	parent, name := `Software\Elo tests`, filepath.Base(t.TempDir())
	variables := userVariables{root: registry.CURRENT_USER, path: parent + `\` + t.Name() + name}
	key, _, err := registry.CreateKey(variables.root, variables.path, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close()
	t.Cleanup(func() {
		_ = registry.DeleteKey(variables.root, variables.path)
		_ = registry.DeleteKey(variables.root, parent)
	})
	if path == "" {
		return variables
	}
	if err := save(key, searchPath, path); err != nil {
		t.Fatal(err)
	}
	return variables
}

func (v userVariables) read(t *testing.T) (value string, kind uint32) {
	t.Helper()
	key, err := registry.OpenKey(v.root, v.path, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close()
	value, kind, err = key.GetStringValue(searchPath)
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		t.Fatal(err)
	}
	return value, kind
}

func TestSearchPathKeepsWhatItHad(t *testing.T) {
	t.Setenv("ELO_TEST_ROOT", `C:\Programs`)
	const mine = `C:\Programs\elo\bin`
	add := func(folders []string) []string { return append(folders, mine) }
	remove := func(folders []string) []string { return slices.DeleteFunc(folders, isFolderCalled(mine)) }
	for name, test := range map[string]struct {
		before string
		save   func(registry.Key, string, string) error
		kind   uint32
		added  string
	}{
		"with variables": {`%USERPROFILE%\bin;;C:\Tools\`, registry.Key.SetExpandStringValue, registry.EXPAND_SZ, `%USERPROFILE%\bin;;C:\Tools\;` + mine},
		"only text":      {`C:\Tools`, registry.Key.SetStringValue, registry.SZ, `C:\Tools;` + mine},
		"nothing yet":    {"", nil, registry.EXPAND_SZ, mine},
	} {
		t.Run(name, func(t *testing.T) {
			variables := newVariables(t, test.before, test.save)
			if err := variables.change(add); err != nil {
				t.Fatal(err)
			}
			if value, kind := variables.read(t); value != test.added || kind != test.kind {
				t.Errorf("got %q of type %d, want %q of type %d", value, kind, test.added, test.kind)
			}
			if err := variables.change(remove); err != nil {
				t.Fatal(err)
			}
			if value, _ := variables.read(t); value != test.before {
				t.Errorf("got %q, want %q", value, test.before)
			}
		})
	}
	for entry, expected := range map[string]bool{
		mine: true, `c:\programs\ELO\bin\`: true, `%ELO_TEST_ROOT%\elo\bin`: true, "": false, `C:\Programs\elo`: false,
	} {
		if isFolderCalled(mine)(entry) != expected {
			t.Errorf("%q: %t", entry, !expected)
		}
	}
}
