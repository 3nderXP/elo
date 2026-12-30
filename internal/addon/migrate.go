package addon

import (
	"context"
	"errors"
	"slices"

	"golang.org/x/sync/errgroup"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/lineup"
)

// Fate is what a change of the Minecraft version means for one addon.
type Fate string

const (
	// Update replaces the file by the one for the new version.
	Update Fate = "update"
	// Restore downloads a file that was missing.
	Restore Fate = "restore"
	// Added is something that the instance does not have, and that a new file needs.
	Added Fate = "add"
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
	// Returning was off because it had nothing for another version, and works in the new one.
	Returning Fate = "turn on"
	// StaysOff was turned off by the user, so only the user turns it on.
	StaysOff Fate = "off"
)

// Change is the fate of one addon. Target is empty when there is no new release.
type Change struct {
	Current Record
	Target  Record
	Fate    Fate
	release Release
	// needs leaves out what the user copied to the folder.
	needs []Dependency
}

func (c Change) isDownloaded() bool {
	return c.Fate == Update || c.Fate == Restore || c.Fate == Added || (c.Fate == Returning && !c.keepsRelease())
}

func (c Change) keepsRelease() bool { return c.Target.ReleaseID == c.Current.ReleaseID }

// arrives tells that the game opens another file, or one that was off.
func (c Change) arrives() bool { return c.isDownloaded() || c.Fate == Returning }

func (c Change) works() bool { return c.arrives() || c.Fate == Unchanged }

// IsIncompatible tells whether the user may want to remove the addon.
func (c Change) IsIncompatible() bool { return c.hasNothing() || c.Fate == Unmanaged }

// hasNothing leaves out what Elo cannot know about.
func (c Change) hasNothing() bool { return c.Fate == Unavailable || c.Fate == Blocked }

// Migration is a checked change of version that waits for the user's confirmation.
type Migration struct {
	Instance instance.Name
	From     instance.MinecraftVersion
	To       instance.MinecraftVersion
	Changes  []Change
	// Problems has what would not work together in the new version.
	Problems []lineup.Problem
	// Unverified has the names of the mods whose requirements are not known.
	Unverified []string
	manager    Manager
}

// TurnedOff returns what stops being opened by the game, because it does not work in the new
// version.
func (g Migration) TurnedOff() []Record {
	var records []Record
	for _, change := range g.Changes {
		if change.hasNothing() && !change.Current.File.IsOff() {
			records = append(records, change.Current)
		}
	}
	return records
}

func (m Manager) PlanMigration(ctx context.Context, name instance.Name, version instance.MinecraftVersion) (Migration, error) {
	if err := version.Check(); err != nil {
		return Migration{}, err
	}
	planner, target, err := m.newPlanner(name, "")
	if err != nil {
		return Migration{}, err
	}
	planned := Migration{Instance: name, From: target.MinecraftVersion, To: version, manager: m}
	if planned.From.RelationTo(version) == instance.Same {
		return planned, nil
	}
	target.MinecraftVersion = version
	planner.needs = needsOf(target)
	if planned.Changes, planned.Problems, err = planner.migrate(ctx); err != nil {
		return Migration{}, err
	}
	planned.Unverified = planner.unverified
	external, err := externalFiles(planner.registered, planner.directory)
	for _, installed := range external {
		planned.Changes = append(planned.Changes, Change{Current: installed.Record, Fate: Foreign})
	}
	return planned, err
}

// migrate finds out what a new version of the game means for each addon.
func (p *planner) migrate(ctx context.Context) ([]Change, []lineup.Problem, error) {
	changes := make([]Change, len(p.registered.records))
	group, running := errgroup.WithContext(ctx)
	group.SetLimit(simultaneousRequests)
	for i, record := range p.registered.records {
		group.Go(func() (err error) {
			changes[i], err = p.change(running, record)
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return nil, nil, err
	}
	return p.settleMigration(ctx, changes)
}

func (p *planner) change(ctx context.Context, record Record) (Change, error) {
	change := Change{Current: record, Fate: Unmanaged}
	if record.File.IsOff() && !record.IsWaiting() {
		change.Fate = StaysOff
		return change, nil
	}
	state, err := physicalState(record, p.directory)
	if err != nil {
		return change, err
	}
	source, err := p.sources.find(record.Key.Provider())
	if err == nil && record.File.isValid() {
		change, err = p.compatible(ctx, source, record, state)
	}
	if _, unknown := errors.AsType[UnknownProviderError](err); unknown {
		change, err = p.byItself(record)
	}
	if err != nil || state != Modified {
		return change, err
	}
	change.Fate = Changed
	return change, nil
}

// byItself asks the file, because no provider knows it. Only mods tell for which version they are.
func (p *planner) byItself(record Record) (Change, error) {
	change, id := Change{Current: record, Fate: Unmanaged}, memberID(record)
	mods := p.before
	if member, isResting := p.resting[id]; isResting {
		mods = mods.With(member)
	}
	isWrong := slices.Contains(mods.For(p.game()).Misplaced(), id)
	if isWrong && (record.IsWaiting() || !slices.Contains(mods.Misplaced(), id)) {
		change.Fate = Unavailable
	}
	if isWrong || !record.IsWaiting() {
		return change, nil
	}
	change.Fate, change.Target = Returning, record.turnedOn()
	step := Step{Record: change.Target, Previous: record}
	if free, err := step.hasFreeName(p.directory); err != nil || !free {
		change.Fate = Occupied
		return change, err
	}
	return change, nil
}

func (p *planner) game() lineup.Game {
	return lineup.Game{Version: p.needs.MinecraftVersion, Loader: p.needs.Loader}
}

func (p *planner) compatible(ctx context.Context, provider Provider, record Record, state State) (Change, error) {
	change := Change{Current: record, Fate: Unavailable}
	project, releases, err := p.newestFor(ctx, provider, record)
	if isMissing(err) || (err == nil && len(releases) == 0) {
		return change, nil
	}
	if err != nil {
		return change, err
	}
	target := newRecord(record.Key, project, releases[0])
	if !target.isDownloadable() {
		return change, nil
	}
	target.Origin, target.IsPinned, target.IsLibrary = record.Origin, record.IsPinned, record.IsLibrary
	if record.File.IsOff() && target.ReleaseID == record.ReleaseID {
		target.File = record.File.On()
	}
	change.Target, change.release, change.needs = target, releases[0], releases[0].Dependencies
	change.Fate, err = p.fate(change, state)
	return change, err
}

func (p *planner) newestFor(ctx context.Context, provider Provider, record Record) (Project, []Release, error) {
	project := Project{ID: record.Key.Project(), Slug: record.Slug, Name: record.Name, Type: record.File.Type}
	platform, err := shaderPlatform(ctx, provider, record)
	if err != nil {
		return project, nil, err
	}
	releases, err := provider.CompatibleReleases(ctx, project, needsFor(project.Type, p.needs, platform))
	if len(releases) > 0 {
		releases = []Release{p.bestFor(record, releases)}
	}
	// Files of modpacks are named after the old file, which will not exist anymore.
	if err != nil || len(releases) == 0 || record.Name != record.File.Name {
		return project, releases, err
	}
	described, err := provider.Project(ctx, project.ID)
	project.Name, project.Slug = described.Name, described.Slug
	return project, releases, err
}

// bestFor never goes back to an older release than the installed one, when it also serves. A
// pinned addon only changes when it does not.
func (p *planner) bestFor(record Record, releases []Release) Release {
	at := slices.IndexFunc(releases, func(release Release) bool { return release.ID == record.ReleaseID })
	if at < 0 {
		return p.channel.firstOf(releases)
	}
	if record.IsPinned {
		return releases[at]
	}
	return p.channel.with(releases[at].Channel).firstOf(releases[:at+1])
}

func (p *planner) fate(change Change, state State) (Fate, error) {
	isOff := change.Current.File.IsOff()
	if state == Managed && change.keepsRelease() && !isOff {
		return Unchanged, nil
	}
	if state != Missing && change.Target.File == change.Current.File {
		return Update, nil
	}
	owner, managed := p.registered.findByFile(change.Target.File)
	free, err := isFreeFor(change.Target, p.directory)
	if err != nil || !free || (managed && owner.Key != change.Current.Key) {
		return Occupied, err
	}
	if state == Missing {
		return Restore, nil
	}
	if isOff {
		return Returning, nil
	}
	return Update, nil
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
	return platformOf(releases[0]), nil
}

// refuseRepeatedFiles keeps only the first of two new releases with the same file name.
func refuseRepeatedFiles(changes []Change) {
	taken := map[File]bool{}
	for i, change := range changes {
		if !change.arrives() {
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
			provider, found := findNeeded(changes, change.Current.Key.Provider(), needed)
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
