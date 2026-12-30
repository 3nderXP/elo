package addon

import (
	"cmp"
	"context"
	"path/filepath"
	"time"

	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

// Files changes files. Move must never overwrite. Lock must fail when another process
// has the lock.
type Files interface {
	history.Files
	Lock(path string) (unlock func() error, err error)
}

type Manager struct {
	home      storage.Home
	library   instance.Library
	providers Providers
	files     Files
	history   history.Keeper
}

func NewManager(home storage.Home, library instance.Library, providers Providers, files Files, now func() time.Time) Manager {
	return Manager{home: home, library: library, providers: providers, files: files, history: history.NewKeeper(files, now)}
}

// exclusively keeps other Elo processes from changing anything during the work.
func (m Manager) exclusively(work func() error) error {
	unlock, err := m.files.Lock(m.home.LockFile())
	if err != nil {
		return err
	}
	defer unlock()
	return work()
}

func (m Manager) directory(name instance.Name) string {
	return m.home.InstanceDirectory(string(name))
}

func (m Manager) registry(name instance.Name) (registry, error) {
	if _, err := m.library.Find(name); err != nil {
		return registry{}, err
	}
	return readRegistry(filepath.Join(m.directory(name), registryFile))
}

func (m Manager) Providers() Providers { return m.providers }

func (m Manager) PreferredProvider() (string, error) {
	current, err := settings.Load(m.home)
	return current.PreferredProvider(), err
}

func (m Manager) SetPreferredProvider(name string) error {
	if err := m.CheckProvider(name); err != nil {
		return err
	}
	return m.exclusively(func() error { return settings.SetPreferredProvider(m.home, name) })
}

// PreferredChannel is the least finished kind of release that the user accepts.
func (m Manager) PreferredChannel() (Channel, error) { return m.channel("") }

func (m Manager) SetPreferredChannel(channel Channel) error {
	return m.exclusively(func() error { return settings.SetPreferredChannel(m.home, string(channel)) })
}

func (m Manager) channel(chosen Channel) (Channel, error) {
	if chosen != "" {
		return chosen, nil
	}
	current, err := settings.Load(m.home)
	if err != nil {
		return "", err
	}
	// A file edited by hand may have anything.
	preferred, err := ParseChannel(current.PreferredChannel())
	if err != nil {
		return Stable, nil
	}
	return cmp.Or(preferred, Stable), nil
}

// CheckProvider tells whether a provider can be the preferred one, which has to have mods.
func (m Manager) CheckProvider(name string) error {
	provider, err := m.providers.find(name)
	if err == nil && !provider.About().has(Mod) {
		err = ModpacksOnlyError{Name: name}
	}
	return err
}

// provider returns the chosen provider, or the preferred one when none was chosen.
func (m Manager) provider(chosen string) (string, Provider, error) {
	preferred, err := m.PreferredProvider()
	if err != nil {
		return "", nil, err
	}
	name := cmp.Or(chosen, preferred)
	provider, err := m.providers.find(name)
	return name, provider, err
}

// Search has what the user is looking for. Without an instance, the active one tells
// what is compatible. Without a provider, the preferred one answers.
type Search struct {
	Text     string
	Type     Type
	Instance instance.Name
	Provider string
	// AnyVersion looks for everything, even when an instance is active.
	AnyVersion bool
	// Only has the addons that may be found. Empty is all of them.
	Only   []Key
	Order  SearchOrder
	Limit  int
	Offset int
}

const largestPage = 100

func (m Manager) Search(ctx context.Context, search Search) (Page, error) {
	if search.Limit < 1 || search.Limit > largestPage || search.Offset < 0 {
		return Page{}, InvalidLimitError{}
	}
	source, provider, err := m.provider(search.Provider)
	if err != nil {
		return Page{}, err
	}
	needs, err := m.searchNeeds(search)
	if err != nil {
		return Page{}, err
	}
	only := projectsFrom(source, search.Only)
	if len(search.Only) > 0 && len(only) == 0 {
		return Page{}, nil
	}
	page, err := provider.Search(ctx, Query{
		Text:   search.Text,
		Type:   search.Type,
		Needs:  needs,
		Only:   only,
		Order:  search.Order,
		Limit:  search.Limit,
		Offset: search.Offset,
	})
	for i, result := range page.Results {
		page.Results[i].Key = NewKey(source, result.ID)
	}
	return page, err
}

// projectsFrom leaves out what other providers have.
func projectsFrom(provider string, keys []Key) []string {
	var projects []string
	for _, key := range keys {
		if key.Provider() == provider {
			projects = append(projects, key.Project())
		}
	}
	return projects
}

func (m Manager) searchNeeds(search Search) (Needs, error) {
	if search.AnyVersion {
		return Needs{}, nil
	}
	current, err := settings.Load(m.home)
	if err != nil {
		return Needs{}, err
	}
	name := cmp.Or(search.Instance, instance.Name(current.ActiveInstance()))
	if name == "" {
		return Needs{}, nil
	}
	target, err := m.library.Find(name)
	if err != nil {
		return Needs{}, err
	}
	needs := needsOf(target)
	if search.Type != Mod {
		needs.Loader = ""
	}
	return needs, nil
}

// Snapshot remembers the registry of an instance. The caller must have the lock.
func (m Manager) Snapshot(name instance.Name) (restore func() error, err error) {
	return storage.Snapshot(filepath.Join(m.directory(name), registryFile))
}

func needsOf(target instance.Instance) Needs {
	var needs Needs
	if target.MinecraftVersion != instance.UnknownVersion {
		needs.MinecraftVersion = string(target.MinecraftVersion)
	}
	if target.Loader != instance.Vanilla && target.Loader != instance.UnknownLoader {
		needs.Loader = string(target.Loader)
	}
	return needs
}
