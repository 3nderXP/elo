package addon

import (
	"context"
	"slices"
)

// Found is a project with its newest compatible release.
type Found struct {
	Key      Key
	Project  Project
	Release  Release
	provider Provider
}

// Find looks for a project, compatible with an instance when there is one.
func (m Manager) Find(ctx context.Context, order Order) (Found, error) {
	source, provider, err := m.provider(order.Provider)
	if err != nil {
		return Found{}, err
	}
	needs, err := m.needsFor(order)
	if err != nil {
		return Found{}, err
	}
	project, err := provider.Project(ctx, order.Addon)
	if err != nil {
		return Found{}, err
	}
	releases, err := provider.CompatibleReleases(ctx, project, needsFor(project.Type, needs, order.Platform))
	if err != nil {
		return Found{}, err
	}
	release, err := m.choose(order, project, releases)
	if err != nil {
		return Found{}, err
	}
	return Found{Key: NewKey(source, project.ID), Project: project, Release: release, provider: provider}, nil
}

func (m Manager) needsFor(order Order) (Needs, error) {
	if order.Instance == "" || order.Release != "" {
		return Needs{}, nil
	}
	target, err := m.library.Find(order.Instance)
	return needsOf(target), err
}

func (m Manager) choose(order Order, project Project, releases []Release) (Release, error) {
	if len(releases) == 0 {
		return Release{}, NoCompatibleReleaseError{Name: project.Name}
	}
	if order.Release == "" {
		channel, err := m.channel(order.Channel)
		return channel.firstOf(releases), err
	}
	at := slices.IndexFunc(releases, func(release Release) bool {
		return release.ID == order.Release || release.Number == order.Release
	})
	if at < 0 {
		return Release{}, ReleaseNotFoundError{Name: project.Name, Release: order.Release}
	}
	return releases[at], nil
}

// Compare tells whether the release is newer than another one, and completes it with what
// it changes. A release that the provider does not have anymore counts as older.
func (f Found) Compare(ctx context.Context, other string) (completed Found, isNewer bool, err error) {
	releases, err := f.provider.Releases(ctx, []string{f.Release.ID, other})
	if err != nil {
		return f, false, err
	}
	isNewer = true
	for _, release := range releases {
		if release.ID == other {
			isNewer = f.Release.isAfter(release)
		}
		if release.ID == f.Release.ID {
			f.Release = release
		}
	}
	return f, isNewer, nil
}

// Download saves the file of the release, if it is exactly what the provider described.
func (f Found) Download(ctx context.Context, path string) error {
	return fetch(ctx, f.provider, f.Project.Name, f.Release.File, path)
}
