package addon

import (
	"context"
	"slices"

	"github.com/3nderXP/elo/internal/instance"
)

// Cleanup is a checked removal of dependencies that nothing needs anymore.
type Cleanup struct {
	Orphans []Record
	// Kept tells why other orphans stay, and with them everything that they need.
	Kept     []error
	instance instance.Name
	manager  Manager
}

func (m Manager) PlanCleanup(name instance.Name) (Cleanup, error) {
	registered, err := m.registry(name)
	if err != nil {
		return Cleanup{}, err
	}
	planned := Cleanup{instance: name, manager: m}
	planned.Orphans, planned.Kept = removableOrphans(registered, m.directory(name))
	return planned, nil
}

// removableOrphans starts again whenever it finds one that must stay, because what that
// one needs must stay too.
func removableOrphans(registered registry, directory string) (removable []Record, kept []error) {
	staying := map[Key]bool{}
	for {
		removable = registered.orphans(staying)
		found := false
		for _, orphan := range removable {
			if problem := checkRemovable(orphan, directory); problem != nil {
				staying[orphan.Key], found = true, true
				kept = append(kept, problem)
			}
		}
		if !found {
			return removable, kept
		}
	}
}

// Apply removes only what the user accepted and is still an orphan.
func (c Cleanup) Apply() (removed int, err error) {
	err = c.manager.exclusively(func() error {
		registered, err := c.manager.registry(c.instance)
		if err != nil {
			return err
		}
		directory := c.manager.directory(c.instance)
		orphans, _ := removableOrphans(registered, directory)
		for _, orphan := range orphans {
			if !slices.Contains(keysOf(c.Orphans), orphan.Key) {
				continue
			}
			if err := removeFile(&registered, orphan, directory); err != nil {
				return err
			}
			removed++
		}
		return nil
	})
	return removed, err
}

// CompleteDependencies records the dependencies that were never recorded, such as those
// of modpack files. Without them, something still needed could look like an orphan.
func (m Manager) CompleteDependencies(ctx context.Context, name instance.Name) error {
	registered, err := m.registry(name)
	if err != nil {
		return err
	}
	found, err := m.findDependencies(ctx, registered)
	if err != nil || len(found) == 0 {
		return err
	}
	return m.exclusively(func() error {
		registered, err := m.registry(name)
		if err != nil {
			return err
		}
		for _, record := range registered.records {
			dependencies, isNew := found[record.Key]
			if !isNew || record.knowsDependencies {
				continue
			}
			record.Dependencies, record.knowsDependencies = dependencies, true
			if err := registered.put(record); err != nil {
				return err
			}
		}
		return registered.write()
	})
}

func (m Manager) findDependencies(ctx context.Context, registered registry) (map[Key][]Key, error) {
	found := map[Key][]Key{}
	incomplete := map[string][]Record{}
	for _, record := range registered.records {
		if record.knowsDependencies {
			continue
		}
		source := record.Key.provider()
		if source == localSource {
			found[record.Key] = nil
			continue
		}
		incomplete[source] = append(incomplete[source], record)
	}
	for source, records := range incomplete {
		if err := m.askDependencies(ctx, source, records, found); err != nil {
			return nil, err
		}
	}
	return found, nil
}

func (m Manager) askDependencies(ctx context.Context, source string, records []Record, found map[Key][]Key) error {
	provider, err := m.providers.find(source)
	if err != nil {
		return err
	}
	ids := make([]string, len(records))
	for i, record := range records {
		ids[i] = record.ReleaseID
	}
	releases, err := provider.Releases(ctx, ids)
	if err != nil {
		return err
	}
	byID := map[string]Release{}
	for _, release := range releases {
		byID[release.ID] = release
	}
	for _, record := range records {
		release, exists := byID[record.ReleaseID]
		if !exists {
			return ProjectNotFoundError{Text: record.Name}
		}
		if found[record.Key], err = dependencyKeys(ctx, source, provider, release); err != nil {
			return err
		}
	}
	return nil
}

func dependencyKeys(ctx context.Context, source string, provider Provider, release Release) ([]Key, error) {
	var keys []Key
	for _, dependency := range release.Dependencies {
		project := dependency.ProjectID
		if project == "" {
			needed, err := findRelease(ctx, provider, dependency.ReleaseID)
			if err != nil {
				return nil, err
			}
			project = needed.ProjectID
		}
		keys = append(keys, NewKey(source, project))
	}
	return keys, nil
}
