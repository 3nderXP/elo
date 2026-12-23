package settings

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/3nderXP/elo/internal/storage"
)

func newHome(t *testing.T) storage.Home {
	t.Helper()
	return storage.Home(filepath.Join(t.TempDir(), "elo"))
}

func TestInitializeCreatesACompleteHome(t *testing.T) {
	home := newHome(t)
	minecraft, err := Initialize(home, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	config, err := os.ReadFile(home.ConfigFile())
	if err != nil {
		t.Fatal(err)
	}
	want := "MINECRAFT_PATH=" + minecraft + "\nACTIVE_INSTANCE=\n" +
		"MANAGED_FOLDERS=mods resourcepacks shaderpacks config saves\nPREFERRED_PROVIDER=modrinth\n"
	if string(config) != want {
		t.Errorf("got %q, want %q", config, want)
	}
	for _, path := range []string{home.StateFile(), home.InstancesDirectory(), home.BackupsDirectory()} {
		if _, err := os.Stat(path); err != nil {
			t.Error(err)
		}
	}
}

func TestInitializeUnderstandsTheHomeShortcut(t *testing.T) {
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	t.Setenv("USERPROFILE", userHome)
	if err := os.Mkdir(filepath.Join(userHome, ".minecraft"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := Initialize(newHome(t), "~/.minecraft")
	want, _ := filepath.EvalSymlinks(filepath.Join(userHome, ".minecraft"))
	if err != nil || got != want {
		t.Errorf("got %q, %v; want %q", got, err, want)
	}
	if _, err := Initialize(newHome(t), "~someone/.minecraft"); err == nil {
		t.Error("the home of another user was accepted")
	}
}

func TestInitializeRefusesASecondRun(t *testing.T) {
	home, minecraft := newHome(t), t.TempDir()
	if _, err := Initialize(home, minecraft); err != nil {
		t.Fatal(err)
	}
	_, err := Initialize(home, minecraft)
	if _, refused := errors.AsType[AlreadyInitializedError](err); !refused {
		t.Errorf("got %v, want AlreadyInitializedError", err)
	}
}

func TestInitializeRefusesAMissingDirectory(t *testing.T) {
	home := newHome(t)
	_, err := Initialize(home, filepath.Join(t.TempDir(), "missing"))
	if _, refused := errors.AsType[DirectoryNotFoundError](err); !refused {
		t.Errorf("got %v, want DirectoryNotFoundError", err)
	}
	if _, err := os.Stat(string(home)); err == nil {
		t.Error("a refused initialization created files")
	}
}

func TestInitializeKeepsAnExistingState(t *testing.T) {
	home := newHome(t)
	if err := os.MkdirAll(string(home), 0o755); err != nil {
		t.Fatal(err)
	}
	const state = "ORIGINAL_mods=backed_up\n"
	if err := os.WriteFile(home.StateFile(), []byte(state), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Initialize(home, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(home.StateFile()); string(got) != state {
		t.Errorf("got %q, want %q", got, state)
	}
}

func TestLoadRequiresInitialization(t *testing.T) {
	_, err := Load(newHome(t))
	if _, refused := errors.AsType[NotInitializedError](err); !refused {
		t.Errorf("got %v, want NotInitializedError", err)
	}
}
