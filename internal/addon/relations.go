package addon

import (
	"context"
	"errors"

	"github.com/3nderXP/elo/internal/instance"
)

// CompleteRecords asks the providers for what was never recorded, such as the names and the
// relations of modpack files. What a provider does not have anymore stays unknown.
func (m Manager) CompleteRecords(ctx context.Context, name instance.Name) error {
	registered, err := m.registry(name)
	if err != nil {
		return err
	}
	completed, err := m.complete(ctx, registered)
	if err != nil || len(completed) == 0 {
		return err
	}
	return m.exclusively(func() error {
		registered, err := m.registry(name)
		if err != nil {
			return err
		}
		for _, record := range completed {
			existing, found := registered.find(record.Key)
			if !found || existing.ReleaseID != record.ReleaseID {
				continue
			}
			record.Origin, record.IsPinned, record.OffFor = existing.Origin, existing.IsPinned, existing.OffFor
			if err := registered.put(record); err != nil {
				return err
			}
		}
		return registered.write()
	})
}

func (m Manager) complete(ctx context.Context, registered registry) ([]Record, error) {
	incomplete := map[string][]Record{}
	for _, record := range registered.records {
		if !record.knowsAll && !record.Key.IsLocal() {
			incomplete[record.Key.Provider()] = append(incomplete[record.Key.Provider()], record)
		}
	}
	var completed []Record
	for name, records := range incomplete {
		provider, err := m.providers.find(name)
		if _, isUnknown := errors.AsType[UnknownProviderError](err); isUnknown {
			continue
		}
		found, err := completeFrom(ctx, provider, records)
		if err != nil {
			return nil, err
		}
		completed = append(completed, found...)
	}
	return completed, nil
}

func completeFrom(ctx context.Context, provider Provider, records []Record) ([]Record, error) {
	releases, err := releasesByID(ctx, provider, records)
	if err != nil {
		return nil, err
	}
	projects, err := projectsByID(ctx, provider, projectsOf(records))
	if err != nil {
		return nil, err
	}
	var completed []Record
	for _, record := range records {
		release, exists := releases[record.ReleaseID]
		if !exists {
			continue
		}
		file, hash := record.File, record.SHA512
		record = record.at(release)
		// The release may have other files, and this one is what is on the disk.
		record.File, record.SHA512 = file, hash
		if record.Dependencies, err = dependencyKeys(ctx, record.Key.Provider(), provider, release); err != nil {
			return nil, err
		}
		if project, exists := projects[record.Key.Project()]; exists {
			record.Name, record.Slug, record.IsLibrary = project.Name, project.Slug, project.IsLibrary
		}
		completed = append(completed, record)
	}
	return completed, nil
}

func projectsOf(records []Record) []string {
	ids := make([]string, len(records))
	for i, record := range records {
		ids[i] = record.Key.Project()
	}
	return ids
}

func releasesByID(ctx context.Context, provider Provider, records []Record) (map[string]Release, error) {
	ids := make([]string, len(records))
	for i, record := range records {
		ids[i] = record.ReleaseID
	}
	releases, err := provider.Releases(ctx, ids)
	byID := make(map[string]Release, len(releases))
	for _, release := range releases {
		byID[release.ID] = release
	}
	return byID, err
}

func projectsByID(ctx context.Context, provider Provider, ids []string) (map[string]Project, error) {
	projects, err := provider.Projects(ctx, ids)
	byID := make(map[string]Project, len(projects))
	for _, project := range projects {
		byID[project.ID] = project
	}
	return byID, err
}

// dependencyKeys leaves out a release that does not exist anymore.
func dependencyKeys(ctx context.Context, source string, provider Provider, release Release) ([]Key, error) {
	var keys []Key
	for _, dependency := range release.Dependencies {
		project, err := projectOf(ctx, provider, dependency)
		if isMissing(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		keys = append(keys, NewKey(source, project))
	}
	return keys, nil
}

func isMissing(err error) bool {
	_, missing := errors.AsType[ProjectNotFoundError](err)
	return missing
}
