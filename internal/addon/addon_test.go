package addon_test

import (
	"cmp"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/platform"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

// catalog is a provider in memory. The content of a file is its address.
type catalog struct {
	projects map[string]addon.Project
	releases []addon.Release
	mutex    sync.Mutex
	needs    []addon.Needs
	query    addon.Query
	corrupt  string
	deleted  string
	contents map[string]string // by address, when it is not the address itself
	// supports has the only Minecraft version of a release. Others support any.
	supports map[string]string
	// beforeDownload runs with the address of each download.
	beforeDownload func(address string) error
	asked          []string // hashes
	isOffline      bool
	hasNoReleases  bool
}

func (c *catalog) About() addon.About {
	return addon.About{Title: "Modrinth", Types: []addon.Type{addon.Mod, addon.ResourcePack, addon.Shader, addon.Modpack}}
}

func (c *catalog) Search(_ context.Context, query addon.Query) (addon.Page, error) {
	c.query = query
	return addon.Page{}, nil
}

func (c *catalog) Project(_ context.Context, id string) (addon.Project, error) {
	project, found := c.projects[id]
	if !found {
		return addon.Project{}, addon.ProjectNotFoundError{Text: id}
	}
	return project, nil
}

func (c *catalog) CompatibleReleases(_ context.Context, project addon.Project, needs addon.Needs) ([]addon.Release, error) {
	if project.ID == c.deleted {
		return nil, addon.ProjectNotFoundError{Text: project.ID}
	}
	if c.hasNoReleases {
		return nil, addon.ProviderError{Provider: "Modrinth", Cause: errors.New("no internet")}
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.needs = append(c.needs, needs)
	return slices.DeleteFunc(slices.Clone(c.releases), func(release addon.Release) bool {
		version := c.supports[release.ID]
		return release.ProjectID != project.ID || (version != "" && version != needs.MinecraftVersion)
	}), nil
}

func (c *catalog) Releases(_ context.Context, ids []string) ([]addon.Release, error) {
	return slices.DeleteFunc(slices.Clone(c.releases), func(release addon.Release) bool {
		return !slices.Contains(ids, release.ID)
	}), nil
}

func (c *catalog) Projects(ctx context.Context, ids []string) ([]addon.Project, error) {
	var found []addon.Project
	for _, id := range ids {
		if project, err := c.Project(ctx, id); err == nil {
			found = append(found, project)
		}
	}
	return found, nil
}

// Newest expects the last release of each project to be the newest.
func (c *catalog) Newest(ctx context.Context, hashes []string, needs addon.Needs, channel addon.Channel) (map[string]addon.Release, error) {
	installed, err := c.Identify(ctx, hashes)
	if err != nil {
		return nil, err
	}
	newest := map[string]addon.Release{}
	for hash, release := range installed {
		compatible, err := c.CompatibleReleases(ctx, addon.Project{ID: release.ProjectID}, needs)
		if err != nil {
			continue
		}
		for _, candidate := range compatible {
			if slices.Contains(channel.Included(), cmp.Or(candidate.Channel, addon.Stable)) {
				newest[hash] = candidate
				break
			}
		}
	}
	return newest, nil
}

func (c *catalog) Identify(_ context.Context, hashes []string) (map[string]addon.Release, error) {
	c.asked = append(c.asked, hashes...)
	if c.isOffline {
		return nil, addon.ProviderError{Provider: "Modrinth", Cause: errors.New("no internet")}
	}
	found := map[string]addon.Release{}
	for _, release := range c.releases {
		if slices.Contains(hashes, release.File.SHA512) {
			found[release.File.SHA512] = release
		}
	}
	return found, nil
}

func (c *catalog) ReadPart(_ context.Context, address string, offset, length int64) ([]byte, error) {
	content := cmp.Or(c.contents[address], address)
	return []byte(content[offset:min(offset+length, int64(len(content)))]), nil
}

func (c *catalog) Download(_ context.Context, address string, destination io.Writer) error {
	if c.beforeDownload != nil {
		if err := c.beforeDownload(address); err != nil {
			return err
		}
	}
	content := cmp.Or(c.contents[address], address)
	if address == c.corrupt {
		content = "something else"
	}
	_, err := io.WriteString(destination, content)
	return err
}

// publish adds a project whose only release needs others.
func (c *catalog) publish(kind addon.Type, id, file string, needed ...addon.Dependency) {
	hash := sha512.Sum512([]byte(file))
	c.projects[id] = addon.Project{ID: id, Slug: id + "-slug", Name: strings.ToUpper(id), Type: kind}
	c.releases = append(c.releases, addon.Release{
		ID:           id + "-1",
		ProjectID:    id,
		Number:       "1.0",
		File:         addon.RemoteFile{Name: file, Address: file, SHA512: hex.EncodeToString(hash[:])},
		Dependencies: needed,
	})
}

// changeContent gives a release a file that is not its address.
func (c *catalog) changeContent(release, content string) {
	at := slices.IndexFunc(c.releases, func(found addon.Release) bool { return found.ID == release })
	hash := sha512.Sum512([]byte(content))
	c.releases[at].File.SHA512 = hex.EncodeToString(hash[:])
	c.contents[c.releases[at].File.Address] = content
}

// publishFor adds a release for one Minecraft version.
func (c *catalog) publishFor(version string, kind addon.Type, id, file string, needed ...addon.Dependency) {
	c.publish(kind, id, file, needed...)
	added := &c.releases[len(c.releases)-1]
	added.ID = id + "-" + version
	c.supports[added.ID] = version
}

func project(id string) addon.Dependency { return addon.Dependency{ProjectID: id} }

type world struct {
	t       *testing.T
	home    storage.Home
	manager addon.Manager
	catalog *catalog
}

const pack = instance.Name("pack")

func newWorld(t *testing.T) *world {
	t.Helper()
	home := storage.Home(filepath.Join(t.TempDir(), "elo"))
	if _, err := settings.Initialize(home, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	library := instance.NewLibrary(home, time.Now)
	if err := library.Create(pack, "1.21.1", "fabric"); err != nil {
		t.Fatal(err)
	}
	provider := &catalog{projects: map[string]addon.Project{}, supports: map[string]string{}, contents: map[string]string{}}
	providers := addon.Providers{"modrinth": provider}
	return &world{t: t, home: home, catalog: provider, manager: addon.NewManager(home, library, providers, platform.Files{}, time.Now)}
}

func (w *world) path(file string) string {
	return filepath.Join(w.home.InstanceDirectory(string(pack)), filepath.FromSlash(file))
}

func (w *world) write(file, content string) {
	w.t.Helper()
	if err := os.WriteFile(w.path(file), []byte(content), 0o644); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) plan(id string) addon.Installation {
	w.t.Helper()
	planned, err := w.manager.PlanInstallation(w.t.Context(), addon.Order{Instance: pack, Addon: id})
	if err != nil {
		w.t.Fatal(err)
	}
	return planned
}

func (w *world) install(id string) {
	w.t.Helper()
	if err := w.plan(id).Apply(w.t.Context(), ignoreProgress); err != nil {
		w.t.Fatal(err)
	}
}

func ignoreProgress(addon.Progress) {}

// remove leaves the dependencies of the addon.
func (w *world) remove(id string) {
	w.t.Helper()
	removal, err := w.manager.PlanRemoval(pack, "", id)
	if err == nil {
		err = removal.KeepingDependencies().Apply()
	}
	if err != nil {
		w.t.Fatal(err)
	}
}

// requireStates compares "name state" of every addon.
func (w *world) requireStates(want ...string) {
	w.t.Helper()
	list, err := w.manager.List(pack)
	if err != nil {
		w.t.Fatal(err)
	}
	var states []string
	for _, installed := range list {
		states = append(states, installed.Name+" "+string(installed.State))
	}
	if !slices.Equal(states, want) {
		w.t.Errorf("addons are %q, want %q", states, want)
	}
}

// requireNoLeftovers fails if an unfinished download stayed in the instance.
func (w *world) requireNoLeftovers() {
	w.t.Helper()
	if left, _ := filepath.Glob(w.path(".elo-download-*")); len(left) > 0 {
		w.t.Errorf("left behind: %q", left)
	}
}

func requireError[E error](t *testing.T, err error) {
	t.Helper()
	if _, ok := errors.AsType[E](err); !ok {
		t.Errorf("error is %#v, want %T", err, *new(E))
	}
}
