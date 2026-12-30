package addon

import (
	"context"

	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/instance"
)

// Order asks for an addon. Only shaders have a platform. Without a channel, the preferred
// one counts.
type Order struct {
	Instance instance.Name
	Addon    string
	Provider string
	Platform Platform
	Channel  Channel
	// Release is the number or the identifier of a version, for any game. Only Find uses it.
	Release string
}

// Installation is a plan whose first step is what the user asked for.
type Installation struct {
	Plan
	// Suggestions work well with the addon, and are not installed.
	Suggestions []Project
}

func (m Manager) PlanInstallation(ctx context.Context, order Order) (Installation, error) {
	planned, target, err := m.newPlanner(order.Instance, order.Channel)
	if err != nil {
		return Installation{}, err
	}
	planned.platform = order.Platform
	name, _, err := m.provider(order.Provider)
	if err != nil {
		return Installation{}, err
	}
	source, err := planned.sources.find(name)
	if err != nil {
		return Installation{}, err
	}
	release, err := planned.request(ctx, source, order.Addon)
	if err != nil {
		return Installation{}, err
	}
	if err := planned.settle(ctx); err != nil {
		return Installation{}, err
	}
	// They only inform, so the installation does not need them.
	suggestions, _ := planned.suggestions(ctx, source, release)
	return Installation{Plan: planned.result(m, target, history.Install), Suggestions: suggestions}, nil
}

func (m Manager) newPlanner(name instance.Name, chosen Channel) (*planner, instance.Instance, error) {
	registered, err := m.registry(name)
	if err != nil {
		return nil, instance.Instance{}, err
	}
	target, err := m.library.Find(name)
	if err != nil {
		return nil, instance.Instance{}, err
	}
	channel, err := m.channel(chosen)
	if err != nil {
		return nil, instance.Instance{}, err
	}
	found, err := m.rosterOf(target, registered)
	return &planner{
		sources:    newSources(m.providers),
		needs:      needsOf(target),
		channel:    channel,
		directory:  m.directory(name),
		registered: registered,
		before:     found.playing,
		after:      found.playing,
		resting:    found.resting,
		external:   found.external,
		visited:    map[Key]bool{},
		changed:    map[Key]bool{},
	}, target, err
}

func (p *planner) result(m Manager, target instance.Instance, action history.Action) Plan {
	return Plan{
		Instance: target.Name, Steps: p.steps, Problems: p.problems(), Unverified: p.unverified, Unsupported: p.unsupported,
		action: action, manager: m, loader: target.Loader,
	}
}

func (p *planner) suggestions(ctx context.Context, source *source, release Release) ([]Project, error) {
	var ids []string
	for _, optional := range release.Optional {
		key := NewKey(source.name, optional.ProjectID)
		if existing, _ := p.registered.find(key); optional.ProjectID != "" && !existing.isPresent(p.directory) && !p.visited[key] {
			ids = append(ids, optional.ProjectID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	return source.Projects(ctx, ids)
}
