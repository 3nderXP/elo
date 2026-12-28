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
	// Prepare puts in an empty folder what a launcher needs to start the game with a release, in the
	// places that it has in the folder of the game. The launcher downloads the rest.
	Prepare(ctx context.Context, wanted Wanted, folder string, report func(Stage)) error
}

type Release struct {
	Version  string
	IsStable bool
}

// Wanted is one release of a loader for one version of the game.
type Wanted struct {
	Target  instance.Target
	Release string
}

// Stage is what an installation is doing.
type Stage int

const (
	Downloading Stage = iota
	// RunningInstaller is only of the loaders that come with a program of their own.
	RunningInstaller
	Saving
)

// Stages is how many there are.
const Stages = int(Saving) + 1

type Publishers map[instance.Loader]Publisher

// Files moves without overwriting, also between disks.
type Files interface {
	launcher.Locker
	Move(source, destination string) error
}

type Manager struct {
	home       storage.Home
	publishers Publishers
	files      Files
	now        func() time.Time
}

func NewManager(home storage.Home, publishers Publishers, files Files, now func() time.Time) Manager {
	return Manager{home: home, publishers: publishers, files: files, now: now}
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

// RunsInstaller tells whether it takes long, because of a program of the loader.
func (i Installation) RunsInstaller() bool {
	return i.IsNeeded() && i.version == "" && marks[i.Target.Loader].hasInstaller
}

// Name is how the launcher shows it. It is empty when the launcher shows the name of the version.
func (i Installation) Name() string {
	if len(i.lists) == 0 {
		return ""
	}
	return nameInList(i.Target)
}

// Plan needs nothing for the launchers with profiles, which keep the loader of each one in their own
// way, and for the loaders that Elo does not know.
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

// Install prepares everything before it takes the lock, and changes the list only after the version
// is there.
func (m Manager) Install(ctx context.Context, planned Installation, report func(Stage)) error {
	if err := m.install(ctx, planned, report); err != nil {
		return NotInstalledError{Loader: planned.Target.Loader, Cause: err}
	}
	return nil
}

func (m Manager) install(ctx context.Context, planned Installation, report func(Stage)) (err error) {
	var ready prepared
	if planned.version == "" {
		ready, err = m.prepare(ctx, planned, report)
		defer ready.discard()
		if err != nil {
			return err
		}
	}
	unlock, err := m.files.Lock(m.home.LockFile())
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, unlock()) }()
	if planned.version == "" {
		report(Saving)
		planned.version = ready.version.ID
		if err := ready.moveTo(planned.minecraft, m.files); err != nil {
			return err
		}
	}
	return m.addToLists(planned)
}

// releaseFor is the one that the instance asks for, or the recommended one.
func (m Manager) releaseFor(ctx context.Context, planned Installation) (string, error) {
	if planned.release != "" {
		return planned.release, nil
	}
	published, err := m.publishers[planned.Target.Loader].Releases(ctx, planned.Target.Version)
	if err != nil {
		return "", err
	}
	release := recommended(published)
	if release == "" {
		return "", NoReleaseError{Wanted: Wanted{Target: planned.Target}}
	}
	return release, nil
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
