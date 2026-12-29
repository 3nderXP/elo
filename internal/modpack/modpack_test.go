package modpack_test

import (
	"archive/zip"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

const trusted = "https://files.test"

// host has files in memory, by address.
type host map[string]string

func (host) Trusts(address string) bool { return strings.HasPrefix(address, trusted+"/") }

func (host) Origin(address string) (modpack.Origin, bool) {
	project, found := strings.CutPrefix(address, trusted+"/project/")
	if !found {
		return modpack.Origin{}, false
	}
	return modpack.Origin{Key: addon.NewKey("modrinth", project), Project: project, Release: project + "-1"}, true
}

func (h host) Download(_ context.Context, address string, destination io.Writer) error {
	content, found := h[address]
	if !found {
		return addon.ProviderError{Provider: "Test", Cause: errors.New("not found")}
	}
	_, err := io.WriteString(destination, content)
	return err
}

type packedFile map[string]any

// packed describes a file with the right hash and size.
func packed(path, content string, addresses ...string) packedFile {
	hash := sha512.Sum512([]byte(content))
	return packedFile{
		"path": path, "downloads": addresses, "fileSize": len(content),
		"hashes": map[string]string{"sha512": hex.EncodeToString(hash[:])},
	}
}

func (f packedFile) with(key string, value any) packedFile {
	f[key] = value
	return f
}

func onClient(support string) map[string]string { return map[string]string{"client": support} }

type entry struct {
	name    string
	content string
}

func validIndex(files ...packedFile) map[string]any {
	return map[string]any{
		"formatVersion": 1, "game": "minecraft", "versionId": "2.0", "name": "Adventure",
		"dependencies": map[string]string{"minecraft": "1.21.1", "fabric-loader": "0.16.0"},
		"files":        files,
	}
}

func archive(t *testing.T, index map[string]any, entries ...entry) string {
	t.Helper()
	description, err := json.Marshal(index)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "adventure.mrpack")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	writer := zip.NewWriter(file)
	for _, entry := range append(entries, entry{"modrinth.index.json", string(description)}) {
		content, err := writer.Create(entry.name)
		if err == nil {
			_, err = io.WriteString(content, entry.content)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

type world struct {
	t       *testing.T
	home    storage.Home
	library instance.Library
	addons  addon.Manager
	manager modpack.Manager
}

func newWorld(t *testing.T, files host) world {
	t.Helper()
	home := storage.Home(filepath.Join(t.TempDir(), "elo"))
	if _, err := settings.Initialize(home, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	library := instance.NewLibrary(home, time.Now)
	addons := addon.NewManager(home, library, addon.Providers{}, platform.Files{}, time.Now)
	return world{
		t: t, home: home, library: library, addons: addons,
		manager: modpack.NewManager(home, library, addons, modpack.Hosts{Archives: files}, platform.Files{}),
	}
}

const adventure = instance.Name("adventure")

func (w world) create(version instance.MinecraftVersion, loader instance.Loader) {
	w.t.Helper()
	if err := w.library.Create(adventure, version, loader); err != nil {
		w.t.Fatal(err)
	}
}

func (w world) open(path string) modpack.Pack {
	w.t.Helper()
	pack, err := w.manager.Open(path)
	if err != nil {
		w.t.Fatal(err)
	}
	return pack
}

func (w world) importPack(path string) error {
	w.t.Helper()
	planned, err := w.manager.PlanImport(adventure, w.open(path))
	if err != nil {
		w.t.Fatal(err)
	}
	return planned.Apply(w.t.Context(), ignoreProgress)
}

func ignoreProgress(addon.Progress) {}

func (w world) path(file string) string {
	return filepath.Join(w.home.InstanceDirectory(string(adventure)), filepath.FromSlash(file))
}

func (w world) write(file, content string) {
	w.t.Helper()
	if err := os.WriteFile(w.path(file), []byte(content), 0o644); err != nil {
		w.t.Fatal(err)
	}
}

// manage writes an addon that the user installed.
func (w world) manage(key addon.Key, path, content string) {
	w.t.Helper()
	w.write(path, content)
	file, err := addon.ParseFile(path)
	if err != nil {
		w.t.Fatal(err)
	}
	hash := sha512.Sum512([]byte(content))
	record := addon.Record{Key: key, Slug: key.Project(), Name: key.Project(), ReleaseID: "old", File: file, SHA512: hex.EncodeToString(hash[:]), Origin: addon.Chosen}
	if err := addon.Register(w.path(""), []addon.Record{record}); err != nil {
		w.t.Fatal(err)
	}
}

func (w world) requireContent(file, want string) {
	w.t.Helper()
	content, err := os.ReadFile(w.path(file))
	if err != nil || string(content) != want {
		w.t.Errorf("%s has %q, %v; want %q", file, content, err, want)
	}
}

func (w world) requireAbsent(file string) {
	w.t.Helper()
	if _, err := os.Lstat(w.path(file)); !errors.Is(err, os.ErrNotExist) {
		w.t.Errorf("%s should not exist: %v", file, err)
	}
}

func (w world) requireNoLeftovers() {
	w.t.Helper()
	left, err := filepath.Glob(filepath.Join(w.home.InstancesDirectory(), ".elo-*"))
	if err != nil || len(left) > 0 {
		w.t.Errorf("left behind: %q, %v", left, err)
	}
}

func requireError[E error](t *testing.T, err error) {
	t.Helper()
	if _, ok := errors.AsType[E](err); !ok {
		t.Errorf("error is %#v, want %T", err, *new(E))
	}
}
