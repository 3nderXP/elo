package loader

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/launcher"
	"github.com/3nderXP/elo/internal/settings"
	"github.com/3nderXP/elo/internal/storage"
)

// Publisher is where the authors of a loader publish it.
type Publisher interface {
	// Releases returns nothing for a version of the game that the loader does not have.
	Releases(ctx context.Context, game instance.MinecraftVersion) ([]Release, error)
	// Description returns the file that a launcher reads to start the game with a release. The
	// launcher downloads the rest.
	Description(ctx context.Context, game instance.MinecraftVersion, release string) ([]byte, error)
}

type Release struct {
	Version  string
	IsStable bool
}

// Publishers has the loaders that are only one file. The others need a program of their own to be
// installed.
type Publishers map[instance.Loader]Publisher

type Manager struct {
	home       storage.Home
	publishers Publishers
	locker     launcher.Locker
	now        func() time.Time
}

func NewManager(home storage.Home, publishers Publishers, locker launcher.Locker, now func() time.Time) Manager {
	return Manager{home: home, publishers: publishers, locker: locker, now: now}
}

// Installation is what a launcher still needs to start the game with a loader.
type Installation struct {
	Target instance.Target

	minecraft string
	// release is the one that the instance asks for. It is empty when any serves.
	release string
	// version is empty while it has to be downloaded.
	version string
	// lists are the ones of the launcher that do not have it.
	lists []string
}

func (i Installation) IsNeeded() bool {
	return i.minecraft != "" && (i.version == "" || len(i.lists) > 0)
}

// Name is how the launcher shows it. It is empty when the launcher shows the name of the version.
func (i Installation) Name() string {
	if len(i.lists) == 0 {
		return ""
	}
	return nameInList(i.Target)
}

// Plan needs nothing for the launchers with profiles, which keep the loader of each one in their own
// way, and for the loaders that Elo cannot install.
func (m Manager) Plan(target instance.Target, release string, chosen launcher.Launcher) Installation {
	planned := Installation{Target: target, release: release}
	_, isPublished := m.publishers[target.Loader]
	minecraft := m.minecraft()
	if !isPublished || chosen.HasProfiles || minecraft == "" || !isKnown(target.Version) {
		return planned
	}
	planned.minecraft = minecraft
	planned.version = newestFor(Installed(minecraft), target, release).ID
	if chosen.ListsInstallations {
		planned.lists = listsWithout(minecraft, func(id string) bool { return Read(minecraft, id).serves(target, release) })
	}
	return planned
}

func isKnown(version instance.MinecraftVersion) bool {
	return version != "" && version != instance.UnknownVersion
}

func (m Manager) minecraft() string {
	current, _ := settings.Load(m.home)
	minecraft, _ := current.MinecraftDirectory()
	return minecraft
}

func newestFor(installed []Version, target instance.Target, release string) Version {
	var newest Version
	for _, version := range installed {
		if version.serves(target, release) && (newest.ID == "" || compareReleases(version.Release, newest.Release) > 0) {
			newest = version
		}
	}
	return newest
}

// Install downloads before it takes the lock, and changes the list only after the version is there.
func (m Manager) Install(ctx context.Context, planned Installation) error {
	if err := m.install(ctx, planned); err != nil {
		return NotInstalledError{Loader: planned.Target.Loader, Cause: err}
	}
	return nil
}

func (m Manager) install(ctx context.Context, planned Installation) (err error) {
	var missing description
	if planned.version == "" {
		if missing, err = m.describe(ctx, planned); err != nil {
			return err
		}
	}
	unlock, err := m.locker.Lock(m.home.LockFile())
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, unlock()) }()
	if planned.version == "" {
		planned.version = missing.id
		if err := missing.writeIn(planned.minecraft); err != nil {
			return err
		}
	}
	return m.addToLists(planned)
}

func (m Manager) describe(ctx context.Context, planned Installation) (description, error) {
	publisher := m.publishers[planned.Target.Loader]
	release := planned.release
	if release == "" {
		published, err := publisher.Releases(ctx, planned.Target.Version)
		if err != nil {
			return description{}, err
		}
		release = recommended(published)
	}
	if release == "" {
		return description{}, NoReleaseError{Target: planned.Target}
	}
	content, err := publisher.Description(ctx, planned.Target.Version, release)
	if err != nil {
		return description{}, err
	}
	return newDescription(content, planned.Target)
}

// recommended is the newest stable release or, while there is none, the newest one.
func recommended(published []Release) string {
	stable := slices.DeleteFunc(slices.Clone(published), func(one Release) bool { return !one.IsStable })
	if len(stable) == 0 {
		stable = published
	}
	if len(stable) == 0 {
		return ""
	}
	newest := slices.MaxFunc(stable, func(first, second Release) int { return compareReleases(first.Version, second.Version) })
	return newest.Version
}

func (m Manager) addToLists(planned Installation) error {
	for _, path := range planned.lists {
		if err := addToList(path, nameInList(planned.Target), planned.version, m.now()); err != nil {
			return err
		}
	}
	return nil
}
