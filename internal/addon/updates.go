package addon

import (
	"cmp"
	"context"
	"slices"

	"golang.org/x/sync/errgroup"

	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/lineup"
)

// Verdict tells what an update means for the other addons.
type Verdict string

const (
	Safe Verdict = "safe"
	// NeedsOthers works when other addons change too.
	NeedsOthers Verdict = "needs others"
	// Breaks has no known way to keep everything working.
	Breaks Verdict = "breaks"
)

// Upgrade is a newer release of an installed addon.
type Upgrade struct {
	Current Record
	Release Release
	Verdict Verdict
	// Others has what would change together.
	Others   []Step
	Problems []lineup.Problem
	// IsUnverified tells that Elo does not know what the new release needs.
	IsUnverified bool
	// Obstacle is why the update cannot even be planned, such as something that it needs and
	// that does not exist anymore.
	Obstacle error
}

// isAnother is false for the installed release, which a provider may offer again when it is for
// another game.
func (u Upgrade) isAnother() bool { return u.Release.ID != u.Current.ReleaseID }

// TurnsOn tells that the addon was off because it had nothing for this version of the game.
func (u Upgrade) TurnsOn() bool { return u.Current.IsWaiting() }

// Updates has what can be updated in an instance.
type Updates struct {
	Instance  instance.Name
	Available []Upgrade
	// Pinned and Modified are kept as they are.
	Pinned   []Record
	Modified []Record
	// Off has what the user turned off.
	Off     []Record
	planner *planner
	target  instance.Instance
	manager Manager
}

// FindUpdates asks for newer releases and works out what each one means. Without a
// channel, the preferred one counts.
func (m Manager) FindUpdates(ctx context.Context, name instance.Name, chosen Channel, report func(Progress)) (Updates, error) {
	if err := m.CompleteRecords(ctx, name); err != nil {
		return Updates{}, err
	}
	planned, target, err := m.newPlanner(name, chosen)
	if err != nil {
		return Updates{}, err
	}
	found := Updates{Instance: name, planner: planned, target: target, manager: m}
	candidates, err := found.candidates()
	if err != nil {
		return Updates{}, err
	}
	if found.Available, err = planned.newestOf(ctx, candidates); err != nil {
		return Updates{}, err
	}
	return found, found.judge(ctx, report)
}

// candidates sets aside what must stay as it is.
func (u *Updates) candidates() ([]Record, error) {
	known := integrityOf(u.manager, u.Instance)
	var candidates []Record
	for _, record := range u.planner.registered.records {
		if record.IsPinned {
			u.Pinned = append(u.Pinned, record)
			continue
		}
		if record.File.IsOff() && !record.IsWaiting() {
			u.Off = append(u.Off, record)
			continue
		}
		state, err := known.state(record, u.planner.directory)
		if err != nil {
			return nil, err
		}
		if state == Modified {
			u.Modified = append(u.Modified, record)
		}
		if state == Managed && !record.Key.IsLocal() {
			candidates = append(candidates, record)
		}
	}
	return candidates, nil
}

// question groups the addons that can be asked about together.
type question struct {
	provider string
	needs    Needs
	channel  Channel
}

func (p *planner) newestOf(ctx context.Context, records []Record) ([]Upgrade, error) {
	installed := map[Key]Release{}
	questions := map[question][]Record{}
	for provider, some := range byProvider(records) {
		source, err := p.sources.find(provider)
		if err != nil {
			continue
		}
		releases, err := releasesByID(ctx, source, some)
		if err != nil {
			return nil, err
		}
		for _, record := range some {
			release := releases[record.ReleaseID]
			installed[record.Key] = release
			asked := question{
				provider: provider,
				needs:    needsFor(record.File.Type, p.needs, platformOf(release)),
				channel:  p.channel.with(release.Channel),
			}
			questions[asked] = append(questions[asked], record)
		}
	}
	misplaced := p.before.Misplaced()
	var updates []Upgrade
	for asked, some := range questions {
		found, err := p.ask(ctx, asked, some)
		if err != nil {
			return nil, err
		}
		for _, update := range found {
			// Any release that fits is better than one for another game, even an older one.
			isBetter := update.Release.isAfter(installed[update.Current.Key]) || slices.Contains(misplaced, memberID(update.Current))
			if (isBetter && update.isAnother()) || update.TurnsOn() {
				updates = append(updates, update)
			}
		}
	}
	slices.SortFunc(updates, func(first, second Upgrade) int { return cmp.Compare(first.Current.Name, second.Current.Name) })
	return updates, nil
}

func byProvider(records []Record) map[string][]Record {
	groups := map[string][]Record{}
	for _, record := range records {
		groups[record.Key.Provider()] = append(groups[record.Key.Provider()], record)
	}
	return groups
}

func (p *planner) ask(ctx context.Context, asked question, records []Record) ([]Upgrade, error) {
	source, err := p.sources.find(asked.provider)
	if err != nil {
		return nil, err
	}
	hashes := make([]string, len(records))
	for i, record := range records {
		hashes[i] = record.SHA512
	}
	newest, err := source.Newest(ctx, hashes, asked.needs, asked.channel)
	if err != nil {
		return nil, err
	}
	var updates []Upgrade
	for _, record := range records {
		release, exists := newest[record.SHA512]
		if exists && release.ProjectID == record.Key.Project() && record.at(release).isDownloadable() {
			updates = append(updates, Upgrade{Current: record, Release: release})
		}
	}
	return updates, nil
}

// isAfter never goes back to an older release, which the user may have chosen for its
// channel.
func (r Release) isAfter(installed Release) bool {
	return r.ID != installed.ID && r.PublishedAt.After(installed.PublishedAt)
}

// platformOf keeps the platform of an installed shader, because the registry does not
// have it.
func platformOf(release Release) Platform {
	for _, platform := range []Platform{Iris, Optifine} {
		if slices.Contains(release.Loaders, string(platform)) {
			return platform
		}
	}
	return ""
}

func (u *Updates) judge(ctx context.Context, report func(Progress)) error {
	group, running := errgroup.WithContext(ctx)
	group.SetLimit(simultaneousRequests)
	for i := range u.Available {
		if running.Err() != nil {
			break
		}
		report(Progress{Name: u.Available[i].Current.Name, Done: i, Total: len(u.Available)})
		group.Go(func() error { return u.Available[i].judge(running, u.planner.again()) })
	}
	return cmp.Or(group.Wait(), ctx.Err())
}

// again starts another plan with what is already known.
func (p *planner) again() *planner {
	fresh := *p
	fresh.visited, fresh.changed = map[Key]bool{}, map[Key]bool{}
	fresh.steps, fresh.unverified, fresh.unsupported = nil, nil, nil
	return &fresh
}

func (u *Upgrade) judge(ctx context.Context, planned *planner) error {
	obstacle, err := planned.attempt(func() error { return planned.replace(ctx, u.Current, u.Release, true) })
	if err != nil {
		return err
	}
	if obstacle != nil {
		u.Obstacle, u.Verdict = obstacle, Breaks
		return nil
	}
	if err := planned.settle(ctx); err != nil {
		return err
	}
	u.Problems = planned.problems()
	u.IsUnverified = len(planned.unverified) > 0
	u.Verdict = Safe
	for _, step := range planned.steps {
		if step.Action == Collide {
			u.Verdict = Breaks
		}
		if step.Action != Keep && !step.IsRequested {
			u.Others = append(u.Others, step)
		}
	}
	if len(u.Problems) > 0 {
		u.Verdict = Breaks
	}
	if u.Verdict == Safe && len(u.Others) > 0 {
		u.Verdict = NeedsOthers
	}
	return nil
}

// Find returns the update of an addon by its identifier or its slug.
func (u Updates) Find(idOrSlug string) (Upgrade, bool) {
	at := slices.IndexFunc(u.Available, func(update Upgrade) bool {
		return update.Current.Slug == idOrSlug || update.Current.Key.Project() == idOrSlug || string(update.Current.Key) == idOrSlug
	})
	if at < 0 {
		return Upgrade{}, false
	}
	return u.Available[at], true
}

// Plan updates only what was chosen, and what has to change with it.
func (u Updates) Plan(ctx context.Context, chosen []Upgrade) (Plan, error) {
	planned := u.planner.again()
	planned.platform = ""
	for _, update := range chosen {
		planned.visited[update.Current.Key], planned.changed[update.Current.Key] = true, true
	}
	for _, update := range chosen {
		if err := planned.replace(ctx, update.Current, update.Release, true); err != nil {
			return Plan{}, err
		}
	}
	if err := planned.settle(ctx); err != nil {
		return Plan{}, err
	}
	plan := planned.result(u.manager, u.target, history.Update)
	plan.Steps = slices.DeleteFunc(plan.Steps, func(step Step) bool { return step.Action == Keep })
	return plan, nil
}

// PlanSafe updates everything that works together, and returns what stays behind. Addons
// of a modpack are left to the update of the modpack, unless they are included.
func (u Updates) PlanSafe(ctx context.Context, includesModpack bool) (plan Plan, left []Upgrade, err error) {
	u.planner = u.planner.again()
	u.planner.keepsModpack = !includesModpack
	var chosen []Upgrade
	for _, update := range u.Available {
		if update.Verdict == Breaks || (update.Current.Origin == FromModpack && !includesModpack) {
			left = append(left, update)
			continue
		}
		chosen = append(chosen, update)
	}
	for {
		if plan, err = u.Plan(ctx, chosen); err != nil {
			return Plan{}, nil, err
		}
		works, breaks := plan.separate(chosen)
		if len(breaks) == 0 {
			return plan, left, nil
		}
		chosen, left = works, append(left, breaks...)
	}
}

// separate finds the updates that are part of a problem. When none is, something that
// changes with them is, so none can be trusted.
func (p Plan) separate(updates []Upgrade) (works, breaks []Upgrade) {
	if len(p.Problems)+len(p.Collisions()) == 0 {
		return updates, nil
	}
	for _, update := range updates {
		isInvolved := slices.ContainsFunc(p.Problems, func(problem lineup.Problem) bool {
			return problem.Member.ID == string(update.Current.Key) || problem.Other.ID == string(update.Current.Key)
		}) || slices.ContainsFunc(p.Steps, func(step Step) bool {
			return step.Action == Collide && step.Key == update.Current.Key
		})
		if isInvolved {
			breaks = append(breaks, update)
			continue
		}
		works = append(works, update)
	}
	if len(breaks) == 0 {
		return nil, updates
	}
	return works, breaks
}
