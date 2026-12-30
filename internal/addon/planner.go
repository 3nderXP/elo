package addon

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/lineup"
	"github.com/3nderXP/elo/internal/manifest"
)

// planner works out everything that a change needs, and what would stop working after it.
type planner struct {
	sources    *sources
	needs      Needs
	platform   Platform
	channel    Channel
	directory  string
	registered registry
	before     lineup.Lineup
	after      lineup.Lineup
	// visited has what is already in the plan, and changed what cannot change again.
	visited    map[Key]bool
	changed    map[Key]bool
	steps      []Step
	unverified []string
	// resting has the mods that are off, and external the ones that Elo does not manage.
	resting  map[string]lineup.Member
	external []Record
	// unsupported has what is turned on without a release for this version of the game.
	unsupported []string
	// keepsModpack leaves the addons of a modpack for its own update.
	keepsModpack bool
}

// request plans what the user asked to install.
func (p *planner) request(ctx context.Context, source *source, idOrSlug string) (Release, error) {
	project, err := source.Project(ctx, idOrSlug)
	if err != nil {
		return Release{}, err
	}
	if project.Type == Shader && p.platform == "" {
		return Release{}, ShaderPlatformNeededError{}
	}
	if project.Type != Shader && p.platform != "" {
		return Release{}, PlatformNotAllowedError{}
	}
	key := NewKey(source.name, project.ID)
	existing, isThere := p.present(key)
	if isThere && existing.File.IsOff() {
		return Release{}, p.wake(ctx, existing, Chosen)
	}
	if isThere {
		p.visited[key] = true
		return Release{}, p.keep(ctx, existing, Chosen)
	}
	release, err := p.choose(ctx, source, project, "")
	if err != nil {
		return Release{}, err
	}
	return release, p.add(ctx, source, project, release, Chosen)
}

func (p *planner) present(key Key) (Record, bool) {
	existing, managed := p.registered.find(key)
	return existing, managed && existing.isPresent(p.directory)
}

// add plans a project before what it needs, so the list starts with the most important.
func (p *planner) add(ctx context.Context, source *source, project Project, release Release, origin Origin) error {
	if project.Type.folder() == "" {
		return UnsupportedTypeError{Name: project.Name, Type: project.Type}
	}
	key := NewKey(source.name, project.ID)
	p.visited[key], p.changed[key] = true, true
	record := newRecord(key, project, release)
	record.Origin = origin
	step, err := p.step(record, release.File)
	if err != nil {
		return err
	}
	step.IsRequested = origin == Chosen
	if step.Action == Reuse {
		// The user put it there, so a cleanup must not take it away.
		step.Origin = Chosen
		p.takeOver(record.File)
	}
	at := len(p.steps)
	p.steps = append(p.steps, step)
	if err := p.introduce(ctx, source, record, release); err != nil {
		return err
	}
	p.steps[at].Dependencies, err = p.addDependencies(ctx, source, record, release)
	return err
}

// takeOver leaves out a file that will have another record.
func (p *planner) takeOver(file File) {
	existing, managed := p.registered.findByFile(file)
	if !managed {
		existing = Record{File: file}
	}
	p.after = p.after.Without(memberID(existing))
}

// introduce puts a mod among the ones that will be loaded.
func (p *planner) introduce(ctx context.Context, source *source, record Record, release Release) error {
	if record.File.Type != Mod {
		return nil
	}
	contents, err := source.peek(ctx, release)
	if err != nil {
		return err
	}
	member, before := memberOf(record, contents), p.after
	p.after = before.With(member)
	if !p.after.Knows(member.ID) {
		p.after = before.WithUnread(member)
		p.unverified = append(p.unverified, record.Name)
	}
	return nil
}

// keep also looks for what the addon needs, because the user may have deleted it.
func (p *planner) keep(ctx context.Context, record Record, origin Origin) error {
	record.Origin = strongest(record.Origin, origin)
	p.steps = append(p.steps, Step{Record: record, Action: Keep, IsRequested: origin == Chosen})
	for _, needed := range record.Dependencies {
		// The addon stays as it is, also when what it needs cannot be found.
		if _, err := p.attempt(func() error { return p.addNeeded(ctx, needed, "") }); err != nil {
			return err
		}
	}
	return nil
}

// addDependencies leaves out what cannot be found when the file itself tells what it needs,
// because the provider may name a project that only serves another loader. If the file needs
// it, that is one of the problems of the plan.
func (p *planner) addDependencies(ctx context.Context, source *source, record Record, release Release) ([]Key, error) {
	var keys []Key
	for _, dependency := range release.Dependencies {
		obstacle, err := p.attempt(func() error {
			project, err := projectOf(ctx, source, dependency)
			if err != nil {
				return err
			}
			key := NewKey(source.name, project)
			keys = append(keys, key)
			return p.addNeeded(ctx, key, dependency.ReleaseID)
		})
		if err == nil && !p.after.Knows(memberID(record)) {
			err = obstacle
		}
		if err != nil {
			return nil, err
		}
	}
	return keys, nil
}

// isObstacle tells that something cannot be used, which another release may solve. Any other
// error, such as having no internet, ends the plan.
func isObstacle(err error) bool {
	_, hasNoRelease := errors.AsType[NoCompatibleReleaseError](err)
	_, isUnsupported := errors.AsType[UnsupportedTypeError](err)
	_, isCorrupt := errors.AsType[CorruptDownloadError](err)
	return isMissing(err) || hasNoRelease || isUnsupported || isCorrupt
}

// attempt takes back what was planned when it finds an obstacle.
func (p *planner) attempt(change func() error) (obstacle, err error) {
	before := *p
	before.visited, before.changed = maps.Clone(p.visited), maps.Clone(p.changed)
	before.steps, before.unverified = slices.Clone(p.steps), slices.Clone(p.unverified)
	before.unsupported = slices.Clone(p.unsupported)
	err = change()
	if !isObstacle(err) {
		return nil, err
	}
	*p = before
	return err, nil
}

func projectOf(ctx context.Context, provider Provider, dependency Dependency) (string, error) {
	if dependency.ProjectID != "" {
		return dependency.ProjectID, nil
	}
	release, err := findRelease(ctx, provider, dependency.ReleaseID)
	return release.ProjectID, err
}

// addNeeded plans once a project that needs itself, even indirectly.
func (p *planner) addNeeded(ctx context.Context, key Key, releaseID string) error {
	if p.visited[key] {
		return nil
	}
	existing, isThere := p.present(key)
	if isThere && existing.File.IsOff() {
		return p.wake(ctx, existing, Needed)
	}
	if isThere {
		p.visited[key] = true
		return p.keep(ctx, existing, Needed)
	}
	source, err := p.sources.find(key.Provider())
	if err != nil {
		return err
	}
	project, err := source.Project(ctx, key.Project())
	if err != nil {
		return err
	}
	release, err := p.choose(ctx, source, project, releaseID)
	if err != nil {
		return err
	}
	isByHand, err := p.hasByHand(ctx, source, project, release)
	if err != nil || isByHand {
		return err
	}
	return p.add(ctx, source, project, release, Needed)
}

// hasByHand finds a mod that the user copied to the folder, which another file would
// repeat. The very same file is not one, because Elo can manage it.
func (p *planner) hasByHand(ctx context.Context, source *source, project Project, release Release) (bool, error) {
	if project.Type != Mod {
		return false, nil
	}
	record := newRecord(NewKey(source.name, project.ID), project, release)
	if action, err := actionFor(record, p.registered, p.directory); err != nil || action == Reuse {
		return false, err
	}
	contents, err := source.peek(ctx, release)
	if err != nil {
		return false, err
	}
	with := p.after.With(memberOf(record, contents))
	return slices.ContainsFunc(p.after.NewIn(with), func(problem lineup.Problem) bool {
		return problem.Kind == lineup.Repeated && problem.Member.ID == memberID(record)
	}), nil
}

// choose returns the release that another addon asks for, or the best one. A pinned addon whose
// file is gone comes back in the same version.
func (p *planner) choose(ctx context.Context, source *source, project Project, wantedID string) (Release, error) {
	if existing, managed := p.registered.find(NewKey(source.name, project.ID)); managed && existing.IsPinned {
		wantedID = existing.ReleaseID
	}
	if wantedID != "" {
		return findRelease(ctx, source, wantedID)
	}
	releases, err := source.CompatibleReleases(ctx, project, needsFor(project.Type, p.needs, p.platform))
	if err != nil {
		return Release{}, err
	}
	if len(releases) == 0 {
		return Release{}, NoCompatibleReleaseError{Name: project.Name}
	}
	return p.channel.firstOf(releases), nil
}

func findRelease(ctx context.Context, provider Provider, id string) (Release, error) {
	releases, err := provider.Releases(ctx, []string{id})
	if err != nil {
		return Release{}, err
	}
	if len(releases) == 0 {
		return Release{}, ProjectNotFoundError{Text: id}
	}
	return releases[0], nil
}

// needsFor adapts the needs of an instance to a type of addon. The loader of mods
// means nothing to a resource pack or a shader.
func needsFor(kind Type, needs Needs, platform Platform) Needs {
	if kind == Modpack {
		needs.Loader = ""
	}
	if kind == ResourcePack {
		needs.Loader = "minecraft"
	}
	if kind == Shader {
		needs.Loader = string(platform)
	}
	return needs
}

func newRecord(key Key, project Project, release Release) Record {
	record := Record{Key: key, Slug: project.Slug, Name: project.Name, IsLibrary: project.IsLibrary, File: File{Type: project.Type}}
	return record.at(release)
}

// at returns the record of another release of the same addon. Its dependencies are found
// apart, because some releases do not name the projects.
func (r Record) at(release Release) Record {
	provider := r.Key.Provider()
	r.ReleaseID, r.ReleaseNumber = release.ID, release.Number
	r.File.Name, r.SHA512, r.OffFor = release.File.Name, strings.ToLower(release.File.SHA512), ""
	r.Relations = Relations{
		Optional:          keysIn(provider, release.Optional),
		Incompatible:      keysIn(provider, release.Incompatible),
		Embedded:          keysIn(provider, release.Embedded),
		knowsDependencies: true,
		knowsAll:          true,
	}
	return r
}

func keysIn(provider string, dependencies []Dependency) []Key {
	var keys []Key
	for _, dependency := range dependencies {
		if dependency.ProjectID != "" {
			keys = append(keys, NewKey(provider, dependency.ProjectID))
		}
	}
	return keys
}

func (p *planner) step(record Record, remote RemoteFile) (Step, error) {
	if !record.isDownloadable() {
		return Step{}, CorruptDownloadError{Name: record.Name}
	}
	action, err := actionFor(record, p.registered, p.directory)
	if p.isPlanned(record.File) {
		action = Collide
	}
	return Step{Record: record, Action: action, remote: remote}, err
}

func (r Record) isDownloadable() bool { return r.File.isValid() && r.SHA512 != "" }

func (p *planner) isPlanned(file File) bool {
	return slices.ContainsFunc(p.steps, func(step Step) bool { return step.Action != Remove && step.File == file })
}

// replace plans another release of an addon that is installed.
func (p *planner) replace(ctx context.Context, record Record, release Release, isRequested bool) error {
	source, err := p.sources.find(record.Key.Provider())
	if err != nil {
		return err
	}
	p.visited[record.Key], p.changed[record.Key] = true, true
	target := record.at(release)
	if !target.isDownloadable() {
		return CorruptDownloadError{Name: record.Name}
	}
	if at := slices.IndexFunc(p.steps, func(step Step) bool { return step.Key == record.Key }); at >= 0 {
		target.Origin, isRequested = p.steps[at].Origin, p.steps[at].IsRequested
		p.steps = slices.Delete(p.steps, at, at+1)
	}
	at := len(p.steps)
	step := Step{Record: target, Previous: record, IsRequested: isRequested, remote: release.File}
	if step.Action, err = p.replacementFor(record, target); err != nil {
		return err
	}
	p.steps = append(p.steps, step)
	if err := p.introduce(ctx, source, target, release); err != nil {
		return err
	}
	p.steps[at].Dependencies, err = p.addDependencies(ctx, source, target, release)
	return err
}

// replacementFor accepts the very same file, which the user may have downloaded.
func (p *planner) replacementFor(current, target Record) (Action, error) {
	if current.File == target.File {
		return Replace, nil
	}
	owner, managed := p.registered.findByFile(target.File)
	free, err := isFreeFor(target, p.directory)
	if err != nil || !free || (managed && owner.Key != current.Key) || p.isPlanned(target.File) {
		return Collide, err
	}
	return Replace, nil
}

// settle looks for other releases of the addons that the change would break, until it
// finds nothing more to do. Each addon changes only once, so it always ends.
func (p *planner) settle(ctx context.Context) error {
	for {
		isBetter, err := p.fixOne(ctx)
		if err != nil || !isBetter {
			return err
		}
	}
}

func (p *planner) problems() []lineup.Problem { return p.before.NewIn(p.after) }

func (p *planner) fixOne(ctx context.Context) (bool, error) {
	for _, problem := range p.problems() {
		for _, member := range []lineup.Member{problem.Other, problem.Member} {
			isFixed, err := p.fix(ctx, problem, Key(member.ID))
			if err != nil || isFixed {
				return isFixed, err
			}
		}
	}
	return false, nil
}

// mostTries keeps a plan from reading every release of a project.
const mostTries = 5

func (p *planner) fix(ctx context.Context, problem lineup.Problem, key Key) (bool, error) {
	record, found := p.registered.find(key)
	if !found || p.changed[key] || record.IsPinned || record.Key.IsLocal() || (p.keepsModpack && record.Origin == FromModpack) {
		return false, nil
	}
	if state, err := physicalState(record, p.directory); err != nil || state != Managed {
		return false, err
	}
	source, releases, err := p.newer(ctx, record)
	if err != nil {
		return false, err
	}
	for _, release := range releases[:min(len(releases), mostTries)] {
		contents, err := source.peek(ctx, release)
		if err != nil {
			return false, err
		}
		if !p.solves(problem, record, contents) {
			continue
		}
		obstacle, err := p.attempt(func() error { return p.replace(ctx, record, release, false) })
		if err != nil || obstacle == nil {
			return err == nil, err
		}
	}
	return false, nil
}

func (p *planner) solves(problem lineup.Problem, record Record, contents manifest.Contents) bool {
	with := p.after.With(memberOf(record, contents))
	return with.Knows(memberID(record)) && !slices.ContainsFunc(p.before.NewIn(with), problem.IsAbout)
}

// newer returns the releases after the installed one, the newest first. A project that
// does not exist anymore has none.
func (p *planner) newer(ctx context.Context, record Record) (*source, []Release, error) {
	source, err := p.sources.find(record.Key.Provider())
	if err != nil {
		return nil, nil, nil
	}
	project := Project{ID: record.Key.Project(), Type: record.File.Type}
	releases, err := source.CompatibleReleases(ctx, project, needsFor(project.Type, p.needs, p.platform))
	if isMissing(err) {
		return source, nil, nil
	}
	channel := p.channel
	if at := slices.IndexFunc(releases, func(release Release) bool { return release.ID == record.ReleaseID }); at >= 0 {
		channel = channel.with(releases[at].Channel)
		releases = releases[:at]
	}
	return source, slices.DeleteFunc(slices.Clone(releases), func(release Release) bool { return !channel.accepts(release) }), err
}
