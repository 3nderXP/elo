package parcel

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/link"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/replica"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

type computer struct {
	*testing.T
	home    storage.Home
	library instance.Library
	manager Manager
}

func newComputer(t *testing.T) computer {
	t.Helper()
	home := storage.Home(filepath.Join(t.TempDir(), "elo"))
	if _, err := settings.Initialize(home, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	library := instance.NewLibrary(home, time.Now)
	links := link.NewManager(home, library, platform.Files{})
	contents := replica.NewManager(home, library, links, platform.Files{})
	return computer{t, home, library, NewManager(home, library, contents, platform.Files{})}
}

func (c computer) must(err error) {
	c.Helper()
	if err != nil {
		c.Fatal(err)
	}
}

func (c computer) path(name, file string) string {
	return filepath.Join(c.home.InstanceDirectory(name), filepath.FromSlash(file))
}

func (c computer) put(name, file, content string) {
	c.Helper()
	c.must(os.MkdirAll(filepath.Dir(c.path(name, file)), 0o755))
	c.must(os.WriteFile(c.path(name, file), []byte(content), 0o644))
}

func (c computer) requireContent(name, file, want string) {
	c.Helper()
	content, err := os.ReadFile(c.path(name, file))
	if err != nil || string(content) != want {
		c.Errorf("%s has %q, %v, want %q", file, content, err, want)
	}
}

func (c computer) requireInstances(want int) {
	c.Helper()
	entries, err := os.ReadDir(c.home.InstancesDirectory())
	if err != nil || len(entries) != want {
		c.Errorf("has %v, %v, want %d", entries, err, want)
	}
}

func ignoreProgress(addon.Progress) {}

func (c computer) importFrom(path string, name instance.Name) error {
	opened, err := Open(path)
	if err != nil {
		return err
	}
	planned, err := c.manager.PlanImport(name, opened)
	if err != nil {
		return err
	}
	return planned.Apply(c.Context(), ignoreProgress)
}

func TestInstanceGoesToAnotherComputer(t *testing.T) {
	first, second := newComputer(t), newComputer(t)
	first.must(first.library.Create("adventure", "1.21.1", "fabric"))
	contents := map[string]string{
		"mods/a.jar": "mod", "mods/off.jar.disabled": "turned off", "saves/My World/level.dat": "world", "options.txt": "keys", "xaero/map": "map",
		"addons.conf": "records", "icon.png": "icon", "strange/data": "of a mod", "config/empty.txt": "",
	}
	for file, content := range contents {
		first.put("adventure", file, content)
	}
	path := filepath.Join(t.TempDir(), "adventure.elo")
	planned, err := first.manager.PlanExport(Order{Instance: "adventure", Path: path, Audience: instance.Everything})
	first.must(err)
	first.must(planned.Apply(t.Context(), ignoreProgress))

	opened, err := Open(path)
	second.must(err)
	if want := (instance.Target{Version: "1.21.1", Loader: "fabric"}); opened.Name != "adventure" || opened.Target != want || opened.Size() != planned.Size() {
		t.Errorf("opened %+v", opened)
	}
	second.must(second.importFrom(path, "arrived"))
	for file, content := range contents {
		second.requireContent("arrived", file, content)
	}
	described, err := second.library.Describe("arrived")
	if err != nil || described.Target != opened.Target || strings.Join(described.ExtraPaths, ",") != "strange" {
		t.Errorf("described %+v, %v", described, err)
	}
	if err := second.importFrom(path, "arrived"); !errors.Is(err, instance.AlreadyExistsError{Name: "arrived"}) {
		t.Errorf("got %v", err)
	}
}

func TestExportNeverOverwrites(t *testing.T) {
	c := newComputer(t)
	c.must(c.library.Create("adventure", "", ""))
	c.put("adventure", "mods/a.jar", "mod")
	path := filepath.Join(t.TempDir(), "taken.elo")
	planned, err := c.manager.PlanExport(Order{Instance: "adventure", Path: path, Audience: instance.Everything})
	c.must(err)
	c.must(os.WriteFile(path, []byte("mine"), 0o644))
	if _, err := c.manager.PlanExport(Order{Instance: "adventure", Path: path, Audience: instance.Everything}); !errors.Is(err, storage.FileExistsError{Path: path}) {
		t.Errorf("got %v", err)
	}
	if err := planned.Apply(t.Context(), ignoreProgress); err == nil {
		t.Error("exported over a file")
	}
	content, err := os.ReadFile(path)
	if err != nil || string(content) != "mine" {
		t.Errorf("the file has %q, %v", content, err)
	}
	requireFiles(t, filepath.Dir(path), 1)
}

func requireFiles(t *testing.T, directory string, want int) {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil || len(entries) != want {
		t.Errorf("%s has %v, %v", directory, entries, err)
	}
}

func TestCancelledExportLeavesNothing(t *testing.T) {
	c := newComputer(t)
	c.must(c.library.Create("adventure", "", ""))
	c.put("adventure", "mods/a.jar", "mod")
	c.put("adventure", "mods/b.jar", "mod")
	directory := t.TempDir()
	planned, err := c.manager.PlanExport(Order{Instance: "adventure", Path: filepath.Join(directory, "adventure.elo"), Audience: instance.Everything})
	c.must(err)
	ctx, cancel := context.WithCancel(t.Context())
	if err := planned.Apply(ctx, func(addon.Progress) { cancel() }); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	requireFiles(t, directory, 0)
}

type forged struct {
	manifest map[string]any
	entries  map[string]string
}

func valid() map[string]any {
	return map[string]any{"format": 1, "name": "x", "minecraft": "1.21.1", "loader": "fabric"}
}

func (f forged) write(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "forged.elo")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	archive := zip.NewWriter(file)
	description, err := json.Marshal(f.manifest)
	if err != nil {
		t.Fatal(err)
	}
	f.entries[manifestFile] = string(description)
	for name, content := range f.entries {
		entry, err := archive.Create(name)
		if err == nil {
			_, err = io.WriteString(entry, content)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(archive.Close(), file.Close()); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDangerousParcelsAreRefused(t *testing.T) {
	with := func(manifest map[string]any, key string, value any) map[string]any {
		manifest[key] = value
		return manifest
	}
	one := func(path string) forged {
		return forged{valid(), map[string]string{"files/" + path: "x"}}
	}
	tests := map[string]forged{
		"path outside":            one("../../escape"),
		"absolute path":           one("/etc/escape"),
		"path of Windows":         one("mods\\a.jar"),
		"file of the launcher":    one("launcher_accounts.json"),
		"own metadata":            one("instance.conf"),
		"file beside the content": {valid(), map[string]string{"mods/a.jar": "x"}},
		"line break in the name":  {with(valid(), "loader", "fabric\nACTIVE=x"), map[string]string{}},
		"extra path of accounts":  {with(valid(), "extraPaths", []string{"launcher_accounts.json"}), map[string]string{}},
		"extra path outside":      {with(valid(), "extraPaths", []string{"../x"}), map[string]string{}},
		"no format":               {with(valid(), "format", 0), map[string]string{}},
		"names that differ in case": {
			valid(),
			map[string]string{"files/mods/a.jar": "x", "files/mods/A.jar": "x"},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			c := newComputer(t)
			err := c.importFrom(test.write(t), "arrived")
			_, isInvalid := errors.AsType[InvalidParcelError](err)
			_, isUnsafe := errors.AsType[modpack.UnsafePathError](err)
			if !isInvalid && !isUnsafe {
				t.Errorf("got %v", err)
			}
			c.requireInstances(0)
		})
	}
}

func TestNewerFormatAsksForAnUpdate(t *testing.T) {
	newer := valid()
	newer["format"] = currentFormat + 1
	if _, err := Open(forged{newer, map[string]string{}}.write(t)); !errors.Is(err, NewerFormatError{}) {
		t.Errorf("got %v", err)
	}
}

func TestWhatIsNotAParcel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "text.elo")
	if err := os.WriteFile(path, []byte("not a zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, wrong := range []string{path, filepath.Dir(path)} {
		if _, err := Open(wrong); !errors.Is(err, InvalidParcelError{Path: wrong}) {
			t.Errorf("got %v", err)
		}
	}
}

func TestMissingFileIsNotDamaged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.elo")
	if _, err := Open(path); !errors.Is(err, storage.FileNotFoundError{Path: path}) {
		t.Errorf("got %v", err)
	}
}

func TestDamageIsFound(t *testing.T) {
	c := newComputer(t)
	c.must(c.library.Create("adventure", "", ""))
	random := make([]byte, 1000)
	if _, err := rand.Read(random); err != nil {
		t.Fatal(err)
	}
	c.put("adventure", "mods/a.jar", string(random))
	path := filepath.Join(t.TempDir(), "adventure.elo")
	planned, err := c.manager.PlanExport(Order{Instance: "adventure", Path: path})
	c.must(err)
	c.must(planned.Apply(t.Context(), ignoreProgress))

	content, err := os.ReadFile(path)
	c.must(err)
	position := bytes.Index(content, random)
	if position < 0 {
		t.Fatal("compressed what does not get smaller")
	}
	content[position+500]++
	c.must(os.WriteFile(path, content, 0o644))
	if err := c.importFrom(path, "arrived"); !errors.Is(err, InvalidParcelError{Path: path}) {
		t.Errorf("got %v", err)
	}
	c.requireInstances(1)
}

func TestFriendsDoNotReceiveWhatIsPrivate(t *testing.T) {
	c := newComputer(t)
	c.must(c.library.Create("adventure", "1.21.1", "fabric"))
	for _, file := range []string{"mods/a.jar", "config/a.toml", "saves/world/level.dat", "servers.dat", "xaero/map"} {
		c.put("adventure", file, "content")
	}
	c.put("adventure", "options.txt", "resourcePacks:[\"vanilla\",\"file/a.zip\"]\nlastServer:play.example.org\nfov:0.5\n")
	path := filepath.Join(t.TempDir(), "friends.elo")
	planned, err := c.manager.PlanExport(Order{Instance: "adventure", Path: path})
	c.must(err)
	slices.Sort(planned.LeftOut)
	if want := []string{"saves", "servers.dat", "xaero"}; !slices.Equal(planned.LeftOut, want) {
		t.Errorf("left out %v, want %v", planned.LeftOut, want)
	}
	c.must(planned.Apply(t.Context(), ignoreProgress))
	c.must(c.importFrom(path, "arrived"))
	c.requireContent("arrived", "mods/a.jar", "content")
	c.requireContent("arrived", "options.txt", "resourcePacks:[\"vanilla\",\"file/a.zip\"]\nlastServer:\nfov:0.5\n")
	for _, private := range []string{"saves/world", "servers.dat", "xaero"} {
		if _, err := os.Lstat(c.path("arrived", private)); err == nil {
			t.Errorf("%s was shared", private)
		}
	}
}
