package addon

import (
	"context"
	"slices"
)

// completeNeeds adds what the new files need and the instance does not have. Whatever it
// cannot find blocks who needs it.
func (p *planner) completeNeeds(ctx context.Context, changes []Change) ([]Change, error) {
	// What is added may need something too, so the list grows while it is read.
	for i := 0; i < len(changes); i++ {
		if !changes[i].works() || len(changes[i].needs) == 0 {
			continue
		}
		source, err := p.sources.find(changes[i].Current.Key.Provider())
		if err != nil {
			return nil, err
		}
		var needs []Dependency
		for _, needed := range changes[i].needs {
			added, isByHand, err := p.addition(ctx, source, changes, needed)
			if err != nil {
				return nil, err
			}
			if isByHand {
				continue
			}
			if added.Fate == Added {
				changes = append(changes, added)
			}
			_, isFound := findNeeded(changes, source.name, needed)
			if isFound {
				needs = append(needs, needed)
				continue
			}
			tellsItself, err := p.tellsItsNeeds(ctx, source, changes[i])
			if err != nil {
				return nil, err
			}
			if !tellsItself {
				needs = append(needs, needed)
			}
		}
		changes[i].needs = needs
	}
	return changes, nil
}

// tellsItsNeeds counts more than the provider, which may name a project for another loader.
func (p *planner) tellsItsNeeds(ctx context.Context, source *source, change Change) (bool, error) {
	if change.Target.File.Type != Mod {
		return false, nil
	}
	contents, err := source.peek(ctx, change.release)
	_, isKnown := contents.For(p.needs.Loader)
	return isKnown, err
}

// addition is empty for what is there already, and for what has nothing for the new version.
func (p *planner) addition(ctx context.Context, source *source, changes []Change, needed Dependency) (added Change, isByHand bool, err error) {
	project, isAbsent, err := absentProject(ctx, source, changes, needed)
	if err != nil || !isAbsent {
		return Change{}, false, err
	}
	record := Record{
		Key: NewKey(source.name, project.ID), Slug: project.Slug, Name: project.Name,
		File: File{Type: project.Type}, Origin: Needed, IsLibrary: project.IsLibrary,
	}
	added, err = p.compatible(ctx, source, record, Missing)
	if err != nil || added.Fate != Restore {
		return Change{}, false, err
	}
	added.Fate = Added
	if exists(added.Target.File.in(p.directory)) {
		return Change{}, true, nil
	}
	isByHand, err = p.hasByHand(ctx, source, project, added.release)
	return added, isByHand, err
}

func absentProject(ctx context.Context, source *source, changes []Change, needed Dependency) (project Project, isAbsent bool, err error) {
	if _, isThere := findNeeded(changes, source.name, needed); isThere {
		return Project{}, false, nil
	}
	id, err := projectOf(ctx, source, needed)
	if err == nil {
		project, err = source.Project(ctx, id)
	}
	if isMissing(err) {
		return Project{}, false, nil
	}
	_, isThere := findNeeded(changes, source.name, Dependency{ProjectID: project.ID})
	return project, !isThere, err
}

// dropUseless forgets what only blocked addons need.
func dropUseless(changes []Change) []Change {
	for {
		useful := slices.DeleteFunc(slices.Clone(changes), func(change Change) bool {
			return change.Fate == Added && !isNeededBy(changes, change.Current.Key)
		})
		if len(useful) == len(changes) {
			return useful
		}
		changes = useful
	}
}

func isNeededBy(changes []Change, key Key) bool {
	return slices.ContainsFunc(changes, func(change Change) bool {
		return change.works() && slices.ContainsFunc(change.needs, func(needed Dependency) bool {
			provider, found := findNeeded(changes, change.Current.Key.Provider(), needed)
			return found && provider.Current.Key == key
		})
	})
}
