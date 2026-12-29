package addon

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"golang.org/x/sync/errgroup"
)

// Outlook is what comes with an addon that is not installed, as far as its provider tells without a
// download. The plan of the installation also reads the files, so it may find more.
type Outlook struct {
	// Needs is a tree. Each addon appears only once, as near the top as possible.
	Needs []Companion
	// Includes has what is inside a modpack. Some providers do not tell.
	Includes []Companion
}

type Companion struct {
	Key     Key
	Project Project
	Needs   []Companion
}

const (
	// Libraries need few others, and every level costs requests.
	deepestNeed = 3
	askedAtOnce = 4
)

// Foresee tells what an installation would bring.
func (m Manager) Foresee(ctx context.Context, order Order) (Outlook, error) {
	found, err := m.Find(ctx, order)
	if err != nil {
		return Outlook{}, err
	}
	if found.Project.Type == Modpack {
		included, err := companionsIn(ctx, found, found.Release.Embedded)
		slices.SortFunc(included, func(first, second Companion) int {
			return cmp.Compare(strings.ToLower(first.Project.Name), strings.ToLower(second.Project.Name))
		})
		return Outlook{Includes: included}, err
	}
	needs, err := m.needsFor(order)
	if err != nil {
		return Outlook{}, err
	}
	channel, err := m.channel(order.Channel)
	if err != nil {
		return Outlook{}, err
	}
	search := foresight{root: found, needs: needs, platform: order.Platform, channel: channel, reached: map[Key]bool{found.Key: true}}
	required, err := search.below(ctx, []Release{found.Release}, deepestNeed)
	return Outlook{Needs: required[0]}, err
}

// foresight goes through what an addon needs, one level at a time.
type foresight struct {
	root     Found
	needs    Needs
	platform Platform
	channel  Channel
	reached  map[Key]bool
}

// below returns what each release needs.
func (f foresight) below(ctx context.Context, releases []Release, levels int) ([][]Companion, error) {
	found := make([][]Companion, len(releases))
	var level []*Companion
	for i, release := range releases {
		companions, err := companionsIn(ctx, f.root, release.Dependencies)
		if err != nil {
			return found, err
		}
		found[i] = slices.DeleteFunc(companions, func(one Companion) bool { return f.reached[one.Key] })
		for at := range found[i] {
			f.reached[found[i][at].Key] = true
			level = append(level, &found[i][at])
		}
	}
	if len(level) == 0 || levels == 1 {
		return found, nil
	}
	next, err := f.releasesOf(ctx, level)
	if err != nil {
		return found, err
	}
	needed, err := f.below(ctx, next, levels-1)
	for i, one := range level {
		one.Needs = needed[i]
	}
	return found, err
}

// releasesOf has an empty release for what does not work with the instance.
func (f foresight) releasesOf(ctx context.Context, companions []*Companion) ([]Release, error) {
	releases := make([]Release, len(companions))
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(askedAtOnce)
	for i, one := range companions {
		group.Go(func() error {
			compatible, err := f.root.provider.CompatibleReleases(ctx, one.Project, needsFor(one.Project.Type, f.needs, f.platform))
			if err == nil && len(compatible) > 0 {
				releases[i] = f.channel.firstOf(compatible)
			}
			return err
		})
	}
	return releases, group.Wait()
}

// companionsIn keeps the order of the provider, and leaves out projects that do not exist anymore.
func companionsIn(ctx context.Context, found Found, dependencies []Dependency) ([]Companion, error) {
	ids, err := projectsIn(ctx, found.provider, dependencies)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	projects, err := projectsByID(ctx, found.provider, ids)
	if err != nil {
		return nil, err
	}
	var companions []Companion
	for _, id := range ids {
		if project, exists := projects[id]; exists {
			companions = append(companions, Companion{Key: NewKey(found.Key.Provider(), id), Project: project})
		}
	}
	return companions, nil
}

func projectsIn(ctx context.Context, provider Provider, dependencies []Dependency) ([]string, error) {
	var ids, unnamed []string
	for _, dependency := range dependencies {
		if dependency.ProjectID == "" {
			unnamed = append(unnamed, dependency.ReleaseID)
			continue
		}
		ids = append(ids, dependency.ProjectID)
	}
	if len(unnamed) > 0 {
		releases, err := provider.Releases(ctx, unnamed)
		if err != nil {
			return nil, err
		}
		for _, release := range releases {
			ids = append(ids, release.ProjectID)
		}
	}
	var once []string
	for _, id := range ids {
		if id != "" && !slices.Contains(once, id) {
			once = append(once, id)
		}
	}
	return once, nil
}
