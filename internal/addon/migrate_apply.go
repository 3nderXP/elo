package addon

import (
	"cmp"
	"context"
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sync/errgroup"

	"github.com/3nderXP/elo/internal/instance"
)

const migrationsDirectory = ".elo-migrations"

// ChangeVersion changes only what the instance says about itself.
func (m Manager) ChangeVersion(name instance.Name, version instance.MinecraftVersion) error {
	if err := version.Check(); err != nil {
		return err
	}
	return m.exclusively(func() error {
		if _, err := m.library.Find(name); err != nil {
			return err
		}
		return m.library.SetVersion(name, version)
	})
}

// Apply downloads and checks every new file before it changes the instance. It returns
// the directory with everything that it replaced or removed.
func (g Migration) Apply(ctx context.Context, removeIncompatible bool, report func(Progress)) (backup string, err error) {
	directory := g.manager.directory(g.Instance)
	staging, err := os.MkdirTemp(directory, ".elo-migration-stage-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(staging)
	if err := g.download(ctx, staging, report); err != nil {
		return "", err
	}
	err = g.manager.exclusively(func() error {
		backup, err = g.publish(staging, removeIncompatible)
		return err
	})
	return backup, err
}

func (g Migration) replacements() []Change {
	var replacements []Change
	for _, change := range g.Changes {
		if change.isReplaced() {
			replacements = append(replacements, change)
		}
	}
	return replacements
}

func (g Migration) download(ctx context.Context, staging string, report func(Progress)) error {
	replacements := g.replacements()
	group, running := errgroup.WithContext(ctx)
	group.SetLimit(simultaneousRequests)
	for done, change := range replacements {
		if running.Err() != nil {
			break
		}
		report(Progress{Name: change.Target.Name, Done: done, Total: len(replacements)})
		group.Go(func() error {
			provider, err := g.manager.providers.find(change.Current.Key.Provider())
			if err != nil {
				return err
			}
			return fetch(running, provider, change.Target.Name, change.remote, stagedFile(staging, change.Target.Key))
		})
	}
	return cmp.Or(group.Wait(), ctx.Err())
}

func (g Migration) publish(staging string, removeIncompatible bool) (backup string, err error) {
	registered, err := g.manager.registry(g.Instance)
	if err != nil {
		return "", err
	}
	directory := g.manager.directory(g.Instance)
	if err := g.checkUnchanged(registered, directory, removeIncompatible); err != nil {
		return "", err
	}
	restore, err := g.manager.Snapshot(g.Instance)
	if err != nil {
		return "", err
	}
	if backup, err = g.startBackup(directory); err != nil {
		return "", err
	}
	exchange := exchange{files: g.manager.files, directory: directory, staging: staging, backup: backup}
	if err := g.migrateAll(&exchange, &registered, removeIncompatible); err != nil {
		return backup, errors.Join(err, exchange.undo(), restore())
	}
	return backup, nil
}

func (g Migration) migrateAll(exchange *exchange, registered *registry, removeIncompatible bool) error {
	for _, change := range g.Changes {
		if err := g.migrate(change, exchange, registered, removeIncompatible); err != nil {
			return err
		}
	}
	// The version is last, so an interrupted migration can be repeated.
	if err := registered.write(); err != nil {
		return err
	}
	return g.manager.library.SetVersion(g.Instance, g.To)
}

func (g Migration) checkUnchanged(registered registry, directory string, removeIncompatible bool) error {
	for _, change := range g.Changes {
		if change.Fate == Foreign {
			continue
		}
		record, found := registered.find(change.Current.Key)
		if !found || record.File != change.Current.File || record.SHA512 != change.Current.SHA512 {
			return ChangedError{File: change.Current.File}
		}
		if !change.isReplaced() && !(removeIncompatible && change.IsIncompatible()) {
			continue
		}
		if err := change.checkFile(directory); err != nil {
			return err
		}
	}
	return nil
}

// checkFile keeps what the user changed after the analysis.
func (c Change) checkFile(directory string) error {
	state, err := physicalState(c.Current, directory)
	if err != nil {
		return err
	}
	placed, err := c.isPlaced(directory)
	if err != nil || placed {
		return err
	}
	if state == Modified || (c.isReplaced() && (state == Missing) != (c.Fate == Restore)) {
		return ChangedError{File: c.Current.File}
	}
	return nil
}

// startBackup keeps the format of the Bash version.
func (g Migration) startBackup(directory string) (string, error) {
	parent := filepath.Join(directory, migrationsDirectory)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", err
	}
	backup, err := os.MkdirTemp(parent, g.manager.now().UTC().Format("20060102T150405Z")+".*")
	if err != nil {
		return "", err
	}
	return backup, errors.Join(
		os.Mkdir(filepath.Join(backup, "files"), 0o755),
		os.WriteFile(filepath.Join(backup, "target-version"), []byte(g.To+"\n"), 0o644),
		copyIfExists(g.manager.library.MetadataFile(g.Instance), backup),
		copyIfExists(filepath.Join(directory, registryFile), backup),
	)
}

func copyIfExists(path, directory string) error {
	content, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(directory, filepath.Base(path)), content, 0o644)
}

func (g Migration) migrate(change Change, exchange *exchange, registered *registry, removeIncompatible bool) error {
	if change.isReplaced() {
		if err := exchange.replace(change); err != nil {
			return err
		}
		change.Target.Dependencies = g.dependencyKeys(change)
		return registered.put(change.Target)
	}
	if !removeIncompatible || !change.IsIncompatible() {
		return nil
	}
	if err := exchange.retire(change.Current); err != nil {
		return err
	}
	return registered.remove(change.Current.Key)
}

func (g Migration) dependencyKeys(change Change) []Key {
	var keys []Key
	for _, needed := range change.needs {
		if found, ok := findNeeded(g.Changes, change.Current.Key.Provider(), needed); ok {
			keys = append(keys, found.Current.Key)
		}
	}
	return keys
}
