package addon

import (
	"context"
	"errors"
	"os"
	"slices"

	"golang.org/x/sync/errgroup"

	"github.com/3nderXP/elo/internal/instance"
)

// Fate is what a change of the Minecraft version means for one addon.
type Fate string

const (
	// Update replaces the file by the one for the new version.
	Update Fate = "update"
	// Restore downloads a file that was missing.
	Restore Fate = "restore"
	// Unchanged already is the best file for the new version.
	Unchanged Fate = "keep"
	// Unavailable has nothing for the new version.
	Unavailable Fate = "unavailable"
	// Blocked needs another addon that will not work.
	Blocked Fate = "blocked"
	// Unmanaged has no provider to ask.
	Unmanaged Fate = "unmanaged"
	// Changed was modified by the user, so it is kept.
	Changed Fate = "modified"
	// Occupied has another file in the place of the new one.
	Occupied Fate = "collision"
	// Foreign is not managed by Elo.
	Foreign Fate = "external"
)

// Change is the fate of one addon. Target is empty when there is no new release.
type Change struct {
	Current Record
	Target  Record
	Fate    Fate
	remote  RemoteFile
	needs   []Dependency
}

func (c Change) isReplaced() bool { return c.Fate == Update || c.Fate == Restore }

func (c Change) works() bool { return c.isReplaced() || c.Fate == Unchanged }

// IsIncompatible tells whether the user may want to remove the addon.
func (c Change) IsIncompatible() bool {
	return c.Fate == Unavailable || c.Fate == Unmanaged || c.Fate == Blocked
}

// Migration is a checked change of version that waits for the user's confirmation.
type Migration struct {
	Instance instance.Name
	From     instance.MinecraftVersion
	To       instance.MinecraftVersion
	Changes  []Change
	manager  Manager
}

// A few requests at a time are much faster and stay within the limits of a provider.
const simultaneousRequests = 6

func (m Manager) PlanMigration(ctx context.Context, name instance.Name, version instance.MinecraftVersion) (Migration, error) {
	if err := version.Check(); err != nil {
		return Migration{}, err
	}
	target, err := m.library.Find(name)
	if err != nil {
		return Migration{}, err
	}
	planned := Migration{Instance: name, From: target.MinecraftVersion, To: version, manager: m}
	if planned.From.RelationTo(version) == instance.Same {
		return planned, nil
	}
	registered, err := m.registry(name)
	if err != nil {
		return Migration{}, err
	}
	target.MinecraftVersion = version
	advisor := advisor{manager: m, needs: needsOf(target), directory: m.directory(name), registered: registered}
	if planned.Changes, err = advisor.changes(ctx, registered.records); err != nil {
		return Migration{}, err
	}
	refuseRepeatedFiles(planned.Changes)
	block(planned.Changes)
	external, err := externalFiles(registered, m.directory(name))
	for _, installed := range external {
		planned.Changes = append(planned.Changes, Change{Current: installed.Record, Fate: Foreign})
	}
	return planned, err
}

// advisor finds out what a new version means for each addon.
type advisor struct {
	manager    Manager
	needs      Needs
	directory  string
	registered registry
}

func (a advisor) changes(ctx context.Context, records []Record) ([]Change, error) {
	changes := make([]Change, len(records))
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(simultaneousRequests)
	for i, record := range records {
		group.Go(func() (err error) {
			changes[i], err = a.change(ctx, record)
			return err
		})
	}
	return changes, group.Wait()
}

func (a advisor) change(ctx context.Context, record Record) (Change, error) {
	change := Change{Current: record, Fate: Unmanaged}
	state, err := physicalState(record, a.directory)
	if err != nil {
		return change, err
	}
	provider, err := a.manager.providers.find(record.Key.provider())
	if err == nil && record.File.isValid() {
		change, err = a.compatible(ctx, provider, record, state)
	}
	if _, unknown := errors.AsType[UnknownProviderError](err); unknown {
		err = nil
	}
	if err != nil || state != Modified {
		return change, err
	}
	change.Fate = Changed
	placed, err := change.isPlaced(a.directory)
	if placed {
		change.Fate = Update
	}
	return change, err
}

// isPlaced tells that an interrupted migration already put the new file in the place of
// the old one, without recording it.
func (c Change) isPlaced(directory string) (bool, error) {
	if c.Target.File != c.Current.File {
		return false, nil
	}
	state, err := physicalState(c.Target, directory)
	return state == Managed, err
}

// physicalState reads the file, because the answer decides what will be replaced.
func physicalState(record Record, directory string) (State, error) {
	if !record.File.isValid() {
		return Missing, nil
	}
	path := record.File.in(directory)
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		return Missing, nil
	}
	regular, err := isRegular(path)
	if err != nil || !regular {
		return Modified, err
	}
	hash, err := hashFile(path)
	if err != nil || hash != record.SHA512 {
		return Modified, err
	}
	return Managed, nil
}

func (a advisor) compatible(ctx context.Context, provider Provider, record Record, state State) (Change, error) {
	change := Change{Current: record, Fate: Unavailable}
	project, releases, err := a.newest(ctx, provider, record)
	if _, missing := errors.AsType[ProjectNotFoundError](err); missing || (err == nil && len(releases) == 0) {
		return change, nil
	}
	if err != nil {
		return change, err
	}
	target := newRecord(record.Key, project, releases[0])
	if !target.File.isValid() || target.SHA512 == "" {
		return change, nil
	}
	target.IsDependency = record.IsDependency
	change.Target, change.remote, change.needs = target, releases[0].File, releases[0].Dependencies
	change.Fate, err = a.fate(change, state)
	return change, err
}

func (a advisor) newest(ctx context.Context, provider Provider, record Record) (Project, []Release, error) {
	project := Project{ID: record.Key.project(), Slug: record.Slug, Name: record.Name, Type: record.File.Type}
	platform, err := shaderPlatform(ctx, provider, record)
	if err != nil {
		return project, nil, err
	}
	releases, err := provider.CompatibleReleases(ctx, project, needsFor(project.Type, a.needs, platform))
	// Files of modpacks are named after the old file, which will not exist anymore.
	if err != nil || len(releases) == 0 || record.Name != record.File.Name {
		return project, releases, err
	}
	described, err := provider.Project(ctx, project.ID)
	project.Name, project.Slug = described.Name, described.Slug
	return project, releases, err
}

func (a advisor) fate(change Change, state State) (Fate, error) {
	if state == Managed && change.Target.ReleaseID == change.Current.ReleaseID {
		return Unchanged, nil
	}
	if state != Missing && change.Target.File == change.Current.File {
		return Update, nil
	}
	owner, managed := a.registered.findByFile(change.Target.File)
	free, err := isFreeFor(change.Target, a.directory)
	if err != nil || !free || (managed && owner.Key != change.Current.Key) {
		return Occupied, err
	}
	if state == Missing {
		return Restore, nil
	}
	return Update, nil
}

// isFreeFor also accepts the very same file, which an interrupted migration leaves.
func isFreeFor(record Record, directory string) (bool, error) {
	state, err := physicalState(record, directory)
	return state != Modified, err
}

// shaderPlatform keeps the platform of the installed release, because the registry does
// not have it.
func shaderPlatform(ctx context.Context, provider Provider, record Record) (Platform, error) {
	if record.File.Type != Shader {
		return "", nil
	}
	releases, err := provider.Releases(ctx, []string{record.ReleaseID})
	if err != nil || len(releases) == 0 {
		return "", err
	}
	for _, platform := range []Platform{Iris, Optifine} {
		if slices.Contains(releases[0].Loaders, string(platform)) {
			return platform, nil
		}
	}
	return "", nil
}

// refuseRepeatedFiles keeps only the first of two new releases with the same file name.
func refuseRepeatedFiles(changes []Change) {
	taken := map[File]bool{}
	for i, change := range changes {
		if !change.isReplaced() {
			continue
		}
		if taken[change.Target.File] {
			changes[i].Fate = Occupied
		}
		taken[change.Target.File] = true
	}
}

// block marks the addons that need one that will not work, and then the ones that need
// those, until nothing changes.
func block(changes []Change) {
	for blockOnce(changes) {
	}
}

func blockOnce(changes []Change) (changed bool) {
	for i, change := range changes {
		if change.works() && slices.ContainsFunc(change.needs, func(needed Dependency) bool {
			provider, found := findNeeded(changes, change.Current.Key.provider(), needed)
			return !found || !provider.works()
		}) {
			changes[i].Fate = Blocked
			changed = true
		}
	}
	return changed
}

func findNeeded(changes []Change, source string, needed Dependency) (Change, bool) {
	at := slices.IndexFunc(changes, func(change Change) bool {
		if needed.ProjectID == "" {
			return change.Target.ReleaseID == needed.ReleaseID
		}
		return change.Current.Key == NewKey(source, needed.ProjectID)
	})
	if at < 0 {
		return Change{}, false
	}
	return changes[at], true
}
