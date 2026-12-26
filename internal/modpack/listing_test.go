package modpack_test

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

// publisher has one modpack, without an archive. The last listing is the newest one.
type publisher struct {
	provider
	files    host
	listings []modpack.Listing
	// breaks is how many downloads still fail.
	breaks *int
}

func (publisher) Project(_ context.Context, id string) (addon.Project, error) {
	return addon.Project{ID: id, Slug: id, Name: "Listed", Type: addon.Modpack}, nil
}

func (p publisher) CompatibleReleases(context.Context, addon.Project, addon.Needs) ([]addon.Release, error) {
	return p.releases(), nil
}

func (p publisher) Releases(context.Context, []string) ([]addon.Release, error) {
	return p.releases(), nil
}

func (p publisher) releases() []addon.Release {
	var releases []addon.Release
	for i := range p.listings {
		number := string(rune('1' + i))
		release := addon.Release{ID: number, Number: number, PublishedAt: time.Unix(int64(i), 0)}
		releases = append([]addon.Release{release}, releases...)
	}
	return releases
}

func (p publisher) List(_ context.Context, release string) (modpack.Listing, error) {
	return p.listings[release[0]-'1'], nil
}

func (p publisher) Trusts(address string) bool { return p.files.Trusts(address) }

func (publisher) Origin(string) (modpack.Origin, bool) { return modpack.Origin{}, false }

func (p publisher) Download(ctx context.Context, address string, destination io.Writer) error {
	if *p.breaks > 0 {
		*p.breaks--
		_, _ = io.WriteString(destination, "a")
		return addon.ProviderError{Provider: "Test", Cause: errors.New("the connection broke")}
	}
	return p.files.Download(ctx, address, destination)
}

func listed(path, content string) modpack.ListedFile {
	return modpack.ListedFile{
		Path: path, SHA512: hashOf(content), Size: int64(len(content)), Addresses: []string{"https://other.test/x", trusted + "/" + content},
	}
}

func listing(files ...modpack.ListedFile) modpack.Listing {
	return modpack.Listing{Target: instance.Target{Version: "1.21.1", Loader: "neoforge"}, LoaderVersion: "21.1.2", Files: files}
}

func newWorldOf(t *testing.T, listings ...modpack.Listing) (world, *int) {
	t.Helper()
	files := host{}
	for _, content := range []string{"a 1", "a 2", "b", "config 1", "config 2", "script"} {
		files[trusted+"/"+content] = content
	}
	source := publisher{files: files, listings: listings, breaks: new(int)}
	home := storage.Home(filepath.Join(t.TempDir(), "elo"))
	if _, err := settings.Initialize(home, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	library := instance.NewLibrary(home, time.Now)
	addons := addon.NewManager(home, library, addon.Providers{"packs": source}, platform.Files{}, time.Now)
	hosts := modpack.Hosts{Archives: host{}, Lists: map[string]modpack.Lister{"packs": source}}
	return world{t: t, home: home, library: library, addons: addons, manager: modpack.NewManager(home, library, addons, hosts, platform.Files{})}, source.breaks
}

func (w world) importListed(release string) error {
	pack, discard, err := w.manager.Fetch(w.t.Context(), modpack.Order{Modpack: "listed", Provider: "packs", Release: release})
	defer discard()
	if err != nil {
		return err
	}
	planned, err := w.manager.PlanImport(adventure, pack)
	if err != nil {
		return err
	}
	return planned.Apply(w.t.Context(), ignoreProgress)
}

func TestModpackWithoutAnArchive(t *testing.T) {
	first := listing(listed("mods/a-1.jar", "a 1"), listed("mods/b.jar", "b"), listed("config/x.txt", "config 1"),
		listed("logs/latest.log", "b"), listed("instance.conf", "b"))
	second := listing(listed("mods/a-2.jar", "a 2"), listed("mods/b.jar", "b"), listed("config/x.txt", "config 2"), listed("kubejs/main.js", "script"))
	w, _ := newWorldOf(t, first, second)
	if err := w.importListed("1"); err != nil {
		t.Fatal(err)
	}
	w.requireContent("mods/a-1.jar", "a 1")
	w.requireContent("config/x.txt", "config 1")
	w.requireAbsent("logs")
	installed, err := w.library.Describe(adventure)
	if err != nil || installed.Source != "packs:listed" || installed.SourceVersion != "1" || installed.LoaderVersion != "21.1.2" || installed.Modpack != "Listed" {
		t.Errorf("installed %+v, %v", installed, err)
	}

	pack, discard, found, err := w.manager.FetchUpdate(t.Context(), modpack.UpdateOrder{Instance: adventure})
	defer discard()
	if err != nil || !found {
		t.Fatalf("found %v, %v", found, err)
	}
	planned, err := w.manager.PlanUpdate(t.Context(), adventure, pack, false)
	if err == nil {
		err = planned.Apply(t.Context(), ignoreProgress)
	}
	if err != nil || !planned.KnowsInstalled {
		t.Fatalf("knows what was installed: %v, %v", planned.KnowsInstalled, err)
	}
	w.requireAbsent("mods/a-1.jar")
	w.requireContent("mods/a-2.jar", "a 2")
	w.requireContent("config/x.txt", "config 2")
	w.requireContent("kubejs/main.js", "script")
}

func TestListedFileThatRepeats(t *testing.T) {
	w, _ := newWorldOf(t, listing(listed("config/Name.txt", "b"), listed("config/name.txt", "b")))
	if err := w.importListed(""); err != nil {
		t.Fatal(err)
	}
	w.requireContent("config/Name.txt", "b")
	w, _ = newWorldOf(t, listing(listed("config/Name.txt", "a 1"), listed("config/name.txt", "b")))
	requireError[modpack.CollisionError](t, w.importListed(""))
}

func TestListingsAreNotTrusted(t *testing.T) {
	refused := func(name string, change func(*modpack.Listing), check func(*testing.T, error)) {
		t.Run(name, func(t *testing.T) {
			bad := listing(listed("mods/a.jar", "a 1"))
			change(&bad)
			w, _ := newWorldOf(t, bad)
			check(t, w.importListed(""))
			w.requireAbsent("")
			w.requireNoLeftovers()
		})
	}
	refused("path", func(l *modpack.Listing) { l.Files[0].Path = "../a.jar" }, requireError[modpack.UnsafePathError])
	refused("ignored path", func(l *modpack.Listing) { l.Files[0].Path = "logs/../../a.jar" }, requireError[modpack.UnsafePathError])
	refused("address", func(l *modpack.Listing) { l.Files[0].Addresses = []string{"https://other.test/x"} }, requireError[modpack.UntrustedAddressError])
	refused("no address", func(l *modpack.Listing) { l.Files[0].Addresses = nil }, requireError[modpack.InvalidListingError])
	refused("no hash", func(l *modpack.Listing) { l.Files[0].SHA512 = "" }, requireError[modpack.InvalidListingError])
	refused("size", func(l *modpack.Listing) { l.Files[0].Size = -1 }, requireError[modpack.InvalidListingError])
	refused("no version", func(l *modpack.Listing) { l.Target.Version = "" }, requireError[modpack.InvalidListingError])
	refused("loader", func(l *modpack.Listing) { l.LoaderVersion = "1\nMODPACK=x" }, requireError[modpack.InvalidListingError])
	refused("content", func(l *modpack.Listing) { l.Files[0].SHA512 = hashOf("b") }, requireError[modpack.CorruptFileError])
}

func TestBrokenConnectionIsTriedAgain(t *testing.T) {
	w, breaks := newWorldOf(t, listing(listed("mods/a.jar", "a 1")))
	*breaks = 2
	if err := w.importListed(""); err != nil {
		t.Fatal(err)
	}
	w.requireContent("mods/a.jar", "a 1")
	w, breaks = newWorldOf(t, listing(listed("mods/a.jar", "a 1")))
	*breaks = 3
	requireError[modpack.CorruptFileError](t, w.importListed(""))
}
