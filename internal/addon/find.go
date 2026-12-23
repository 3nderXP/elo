package addon

import (
	"context"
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
	var needs Needs
	if order.Instance != "" {
		target, err := m.library.Find(order.Instance)
		if err != nil {
			return Found{}, err
		}
		needs = needsOf(target)
	}
	project, err := provider.Project(ctx, order.Addon)
	if err != nil {
		return Found{}, err
	}
	releases, err := provider.CompatibleReleases(ctx, project, needsFor(project.Type, needs, order.Platform))
	if err != nil {
		return Found{}, err
	}
	if len(releases) == 0 {
		return Found{}, NoCompatibleReleaseError{Name: project.Name}
	}
	return Found{Key: NewKey(source, project.ID), Project: project, Release: releases[0], provider: provider}, nil
}

// Download saves the file of the release, if it is exactly what the provider described.
func (f Found) Download(ctx context.Context, path string) error {
	return fetch(ctx, f.provider, f.Project.Name, f.Release.File, path)
}
