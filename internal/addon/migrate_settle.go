package addon

import (
	"context"
	"slices"

	"golang.org/x/sync/errgroup"

	"github.com/3nderXP/elo/internal/lineup"
)

// settleMigration looks for releases that work together in the new version of the game, until
// it finds nothing more to do. Each addon gets another release only once.
func (p *planner) settleMigration(ctx context.Context, changes []Change) ([]Change, []lineup.Problem, error) {
	for {
		var err error
		if changes, err = p.completeNeeds(ctx, changes); err != nil {
			return nil, nil, err
		}
		refuseRepeatedFiles(changes)
		block(changes)
		changes = dropUseless(changes)
		if err := p.load(ctx, changes); err != nil {
			return nil, nil, err
		}
		problems := p.problemsAmong(changes)
		isBetter, err := p.fixChange(ctx, changes, problems)
		if err != nil || (!isBetter && !blockMissing(changes, problems)) {
			return changes, problems, err
		}
	}
}

// load puts the new files in the place of the old ones, and leaves out what will not work.
func (p *planner) load(ctx context.Context, changes []Change) error {
	if err := p.peekAll(ctx, changes); err != nil {
		return err
	}
	p.after, p.unverified = p.before.For(p.game()), nil
	for _, change := range changes {
		if change.IsIncompatible() {
			p.after = p.after.Without(memberID(change.Current))
		}
		if member, isMod := p.resting[memberID(change.Current)]; isMod && change.Fate == Returning {
			p.after = p.after.With(member)
		}
		if !change.isDownloaded() {
			continue
		}
		source, err := p.sources.find(change.Target.Key.Provider())
		if err != nil {
			return err
		}
		if err := p.introduce(ctx, source, change.Target, change.release); err != nil {
			return err
		}
	}
	return nil
}

// peekAll reads the new files at the same time, and the sources remember them.
func (p *planner) peekAll(ctx context.Context, changes []Change) error {
	group, running := errgroup.WithContext(ctx)
	group.SetLimit(simultaneousRequests)
	for _, change := range changes {
		if !change.isDownloaded() || change.Target.File.Type != Mod {
			continue
		}
		source, err := p.sources.find(change.Target.Key.Provider())
		if err != nil {
			return err
		}
		group.Go(func() error {
			_, err := source.peek(running, change.release)
			return err
		})
	}
	return group.Wait()
}

// problemsAmong leaves out what is for the old version of the game, because its state already
// says so.
func (p *planner) problemsAmong(changes []Change) []lineup.Problem {
	misplaced := p.after.Misplaced()
	return slices.DeleteFunc(p.problems(), func(problem lineup.Problem) bool {
		at := changeOf(changes, problem.Member)
		return slices.Contains(misplaced, problem.Member.ID) && (at < 0 || !changes[at].works())
	})
}

func changeOf(changes []Change, member lineup.Member) int {
	return slices.IndexFunc(changes, func(change Change) bool { return memberID(change.Current) == member.ID })
}

func (p *planner) fixChange(ctx context.Context, changes []Change, problems []lineup.Problem) (bool, error) {
	for _, problem := range problems {
		for _, member := range []lineup.Member{problem.Other, problem.Member} {
			at := changeOf(changes, member)
			if at < 0 || !changes[at].isReplaceable() || p.changed[changes[at].Current.Key] {
				continue
			}
			other, isBetter, err := p.otherChange(ctx, problem, changes[at])
			if err != nil {
				return false, err
			}
			if isBetter {
				p.changed[other.Current.Key] = true
				changes[at] = other
				return true, nil
			}
		}
	}
	return false, nil
}

// isReplaceable is false for a pinned addon that already works in the new version, and for what no
// provider has.
func (c Change) isReplaceable() bool {
	isFree := !c.Current.IsPinned && !c.Current.Key.IsLocal()
	return c.isDownloaded() || (c.works() && isFree)
}

// otherChange looks for a release that solves a problem, the newest first.
func (p *planner) otherChange(ctx context.Context, problem lineup.Problem, change Change) (Change, bool, error) {
	source, err := p.sources.find(change.Target.Key.Provider())
	if err != nil {
		return change, false, err
	}
	project := Project{ID: change.Target.Key.Project(), Type: change.Target.File.Type}
	releases, err := source.CompatibleReleases(ctx, project, needsFor(project.Type, p.needs, ""))
	if err != nil {
		return change, false, err
	}
	accepted := p.channel.with(change.release.Channel)
	releases = slices.DeleteFunc(slices.Clone(releases), func(release Release) bool {
		return release.ID == change.release.ID || !accepted.accepts(release)
	})
	for _, release := range releases[:min(len(releases), mostTries)] {
		contents, err := source.peek(ctx, release)
		if err != nil {
			return change, false, err
		}
		if !p.solves(problem, change.Target, contents) {
			continue
		}
		other, err := p.with(change, release)
		if err != nil || other.works() {
			return other, err == nil, err
		}
	}
	return change, false, nil
}

// with returns the same change to another release.
func (p *planner) with(change Change, release Release) (Change, error) {
	state, err := physicalState(change.Current, p.directory)
	if err != nil {
		return change, err
	}
	other := change
	other.Target, other.release, other.needs = change.Target.at(release), release, release.Dependencies
	if !other.Target.isDownloadable() {
		other.Fate = Unavailable
		return other, nil
	}
	if change.Fate == Added {
		return other, nil
	}
	other.Fate, err = p.fate(other, state)
	return other, err
}

// blockMissing marks the new files that need something that does not exist for the new version.
func blockMissing(changes []Change, problems []lineup.Problem) (hasBlocked bool) {
	for _, problem := range problems {
		at := changeOf(changes, problem.Member)
		if problem.Kind == lineup.Missing && at >= 0 && changes[at].arrives() {
			changes[at].Fate = Blocked
			hasBlocked = true
		}
	}
	return hasBlocked
}
