package link_test

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

// world is a Minecraft directory with files of the user, and two instances. Only
// alpha has an options.txt and a file in a nested directory, like a modpack.
type world struct {
	t         *testing.T
	home      storage.Home
	minecraft string
	library   instance.Library
	files     link.Files
	original  map[string]string
}

func newWorld(t *testing.T) *world {
	t.Helper()
	root := t.TempDir()
	w := &world{t: t, home: storage.Home(filepath.Join(root, "elo")), files: platform.Files{}}
	minecraft := filepath.Join(root, "minecraft")
	writeFile(t, filepath.Join(minecraft, "mods", "original.jar"), "original mod")
	writeFile(t, filepath.Join(minecraft, "saves", "World", "level.dat"), "original world")
	writeFile(t, filepath.Join(minecraft, "options.txt"), "original options")
	writeFile(t, filepath.Join(minecraft, "launcher.json"), "never touched")

	var err error
	if w.minecraft, err = settings.Initialize(w.home, minecraft); err != nil {
		t.Fatal(err)
	}
	w.library = instance.NewLibrary(w.home, time.Now)
	for _, name := range []instance.Name{"alpha", "beta"} {
		if err := w.library.Create(name, instance.UnknownVersion, instance.Vanilla); err != nil {
			t.Fatal(err)
		}
		writeFile(t, w.inInstance(name, "mods/"+string(name)+".jar"), string(name))
	}
	writeFile(t, w.inInstance("alpha", "options.txt"), "alpha options")
	writeFile(t, w.inInstance("alpha", "macros/scripts/start.js"), "alpha script")
	metadata := w.inInstance("alpha", "instance.conf")
	writeFile(t, metadata, readFile(t, metadata)+"MANAGED_PATHS=options.txt,macros/scripts/start.js\n")

	w.original = w.snapshot()
	return w
}

func (w *world) inInstance(name instance.Name, path string) string {
	return filepath.Join(w.home.InstanceDirectory(string(name)), filepath.FromSlash(path))
}

func (w *world) inMinecraft(path string) string {
	return filepath.Join(w.minecraft, filepath.FromSlash(path))
}

func (w *world) manager() link.Manager {
	return link.NewManager(w.home, w.library, w.files)
}

func (w *world) activate(name instance.Name, mode link.Mode) error {
	activation, err := w.manager().PlanActivation(name, mode)
	if err != nil {
		return err
	}
	return activation.Apply()
}

func (w *world) reset() error {
	reset, err := w.manager().PlanReset()
	if err != nil {
		return err
	}
	return reset.Apply()
}

// backUpLikeBash moves files to the backup without recording it, like the Bash
// version does when it is interrupted.
func (w *world) backUpLikeBash(path string) {
	w.t.Helper()
	backup := filepath.Join(w.home.BackupsDirectory(), filepath.FromSlash(path)+".bak")
	w.must(os.MkdirAll(filepath.Dir(backup), 0o755))
	w.must(os.Rename(w.inMinecraft(path), backup))
}

func (w *world) appendTo(file, line string) {
	w.t.Helper()
	writeFile(w.t, file, readFile(w.t, file)+line+"\n")
}

func (w *world) must(err error) {
	w.t.Helper()
	if err != nil {
		w.t.Fatal(err)
	}
}

// snapshot returns the content of every file and the target of every link in
// .minecraft.
func (w *world) snapshot() map[string]string {
	w.t.Helper()
	found := map[string]string{}
	w.must(filepath.WalkDir(w.minecraft, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(w.minecraft, path)
		if err != nil {
			return err
		}
		if target, err := os.Readlink(path); err == nil {
			found[relative] = "-> " + target
			return nil
		}
		content, err := os.ReadFile(path)
		found[relative] = string(content)
		return err
	}))
	return found
}

func (w *world) requireOriginal() {
	w.t.Helper()
	if got := w.snapshot(); !maps.Equal(got, w.original) {
		w.t.Errorf("the original files did not come back\n got: %v\nwant: %v", got, w.original)
	}
	if state := readFile(w.t, w.home.StateFile()); state != "" {
		w.t.Errorf("records left behind: %q", state)
	}
}

func (w *world) requireActive(name instance.Name) {
	w.t.Helper()
	status, err := w.manager().Status()
	w.must(err)
	if status.Active != name || !status.IsConsistent() {
		w.t.Errorf("status = %+v, want %s active and consistent", status, name)
	}
	if got := readFile(w.t, w.inMinecraft("mods/"+string(name)+".jar")); got != string(name) {
		w.t.Errorf("mods has %q, want the mods of %s", got, name)
	}
	if got := readFile(w.t, filepath.Join(w.home.BackupsDirectory(), "saves.bak", "World", "level.dat")); got != "original world" {
		w.t.Errorf("the backup of the world has %q", got)
	}
}

func (w *world) stateOf(path link.Path) link.State {
	w.t.Helper()
	status, err := w.manager().Status()
	w.must(err)
	for _, listed := range status.Paths {
		if listed.Path == path {
			return listed.State
		}
	}
	w.t.Fatalf("%s is not in the status", path)
	return 0
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}
