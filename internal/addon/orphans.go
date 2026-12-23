package addon

import (
	"context"

	"github.com/3nderXP/elo/internal/instance"
)

// Cleanup is a checked removal of dependencies that nothing needs anymore.
type Cleanup struct {
	Orphans  []Record
	instance instance.Name
	manager  Manager
}

func (m Manager) PlanCleanup(name instance.Name) (Cleanup, error) {
	registered, err := m.registry(name)
	return Cleanup{Orphans: registered.orphans(), instance: name, manager: m}, err
}

// Apply keeps the orphans that changed, and returns why.
func (c Cleanup) Apply() (kept []error, err error) {
	err = c.manager.exclusively(func() error {
		registered, err := c.manager.registry(c.instance)
		if err != nil {
			return err
		}
		kept, err = c.remove(&registered)
		return err
	})
	return kept, err
}

func (c Cleanup) remove(registered *registry) (kept []error, err error) {
	directory := c.manager.directory(c.instance)
	stillOrphan := map[Key]bool{}
	for _, record := range registered.orphans() {
		stillOrphan[record.Key] = true
	}
	for _, orphan := range c.Orphans {
		if !stillOrphan[orphan.Key] {
			continue
		}
		if problem := checkRemovable(orphan, directory); problem != nil {
			kept = append(kept, problem)
			continue
		}
		if err := removeFile(registered, orphan, directory); err != nil {
			return kept, err
		}
	}
	return kept, nil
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
