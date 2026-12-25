package modpack

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/instance"
)

// Update is a checked change to another version of the modpack of an instance.
type Update struct {
	Instance  instance.Name
	Pack      Pack
	Installed instance.Imported
	Changes   []Change
	// KnowsInstalled is false when nobody can tell what the installed version brought. Every
	// file that is different then counts as changed by the user.
	KnowsInstalled bool
	replacesOwn    bool
	manager        Manager
	before, after  baseline
}

// UpdateOrder asks for another version. Without a path, the provider of the modpack is
// asked for a release, or for the newest one that is for the same game.
type UpdateOrder struct {
	Instance instance.Name
	Path     string
	Release  string
	Channel  addon.Channel
}

// IsFromProvider tells whether another version can be found without a file of the user.
func IsFromProvider(installed instance.Imported) bool {
	return installed.Source != "" && !addon.Key(installed.Source).IsLocal() && installed.SourceVersion != ""
}

// FetchUpdate gets the other version. discard must always be called. Without anything
// newer, found is false.
func (m Manager) FetchUpdate(ctx context.Context, order UpdateOrder) (pack Pack, discard func(), found bool, err error) {
	discard = func() {}
	installed, err := m.installed(order.Instance)
	if err != nil {
		return Pack{}, discard, false, err
	}
	if order.Path != "" {
		pack, err := m.Open(order.Path)
		if err == nil && pack.Name != installed.Modpack {
			err = OtherModpackError{Installed: installed.Modpack, Found: pack.Name}
		}
		return pack, discard, pack.Version != installed.Version, err
	}
	key := addon.Key(installed.Source)
	if !IsFromProvider(installed) {
		return Pack{}, discard, false, NoSourceError{Modpack: installed.Modpack}
	}
	asked := Order{
		Modpack: key.Project(), Provider: key.Provider(), Instance: order.Instance,
		Release: order.Release, Channel: order.Channel,
	}
	other, err := m.addons.Find(ctx, asked.toAddon())
	if err != nil || other.Release.ID == installed.SourceVersion {
		return Pack{}, discard, false, err
	}
	other, isNewer, err := other.Compare(ctx, installed.SourceVersion)
	if err != nil || (order.Release == "" && !isNewer) {
		return Pack{}, discard, false, err
	}
	pack, discard, err = m.fetch(ctx, other)
	return pack, discard, true, err
}

func (m Manager) installed(name instance.Name) (instance.Imported, error) {
	if _, err := m.library.Find(name); err != nil {
		return instance.Imported{}, err
	}
	installed, err := m.library.Describe(name)
	if err == nil && installed.Modpack == "" {
		err = NoModpackError{Name: name}
	}
	return installed, err
}

// PlanUpdate compares three things: what the installed version brought, what the other one
// has, and what is in the instance. What the user changed, added, or removed stays so. With
// replacesOwn, the modpack wins where both changed the same file.
func (m Manager) PlanUpdate(ctx context.Context, name instance.Name, pack Pack, replacesOwn bool) (Update, error) {
	installed, err := m.installed(name)
	if err != nil {
		return Update{}, err
	}
	// Without internet, the modpack can still come from a file.
	if err := m.addons.CompleteRecords(ctx, name); err != nil && !isRemote(err) {
		return Update{}, err
	}
	planned := Update{Instance: name, Pack: pack, Installed: installed, replacesOwn: replacesOwn, manager: m}
	if planned.after, err = pack.baseline(m.host); err != nil {
		return Update{}, err
	}
	planned.before, planned.KnowsInstalled = m.brought(ctx, name, installed)
	if err := ctx.Err(); err != nil {
		return Update{}, err
	}
	planned.Changes, err = planned.decide()
	return planned, err
}

// nameAddons replaces the names of files with the ones of the provider. The modpack is
// already in place, and everything works without them, so a failure is not reported.
func (m Manager) nameAddons(ctx context.Context, name instance.Name) {
	_ = m.addons.CompleteRecords(ctx, name)
}

func isRemote(err error) bool {
	_, remote := errors.AsType[addon.ProviderError](err)
	return remote
}

// brought downloads the installed version again when the instance does not remember it.
func (m Manager) brought(ctx context.Context, name instance.Name, installed instance.Imported) (baseline, bool) {
	if remembered, found := readBaseline(m.directory(name), installed); found {
		return remembered, true
	}
	key := addon.Key(installed.Source)
	if !IsFromProvider(installed) {
		return baseline{}, false
	}
	pack, discard, err := m.Fetch(ctx, Order{Modpack: key.Project(), Provider: key.Provider(), Release: installed.SourceVersion})
	defer discard()
	if err != nil {
		return baseline{}, false
	}
	brought, err := pack.baseline(m.host)
	return brought, err == nil
}

func (m Manager) directory(name instance.Name) string { return m.home.InstanceDirectory(string(name)) }

// With returns the changes that have a fate.
func (u Update) With(fate Fate) []Change {
	return slices.DeleteFunc(slices.Clone(u.Changes), func(change Change) bool { return change.Fate != fate })
}

// ChangesLinks tells that the game only sees everything after another activation, because a
// file or folder of its own came or left.
func (u Update) ChangesLinks() bool {
	extras := u.Pack.Extras()
	return slices.ContainsFunc(extras, func(path string) bool { return !slices.Contains(u.Installed.ExtraPaths, path) }) ||
		slices.ContainsFunc(u.With(Removed), func(change Change) bool {
			return !isStandard(change.Path) && !slices.Contains(extras, rootOf(change.Path))
		})
}

// Count tells how many changes have a fate.
func (u Update) Count(fate Fate) int { return len(u.With(fate)) }

// Apply prepares the new files in a separate directory, so a failure changes nothing.
func (u Update) Apply(ctx context.Context, report func(addon.Progress)) error {
	staging, err := os.MkdirTemp(u.manager.home.InstancesDirectory(), ".elo-mrpack-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	needed := u.placed()
	files := slices.DeleteFunc(slices.Clone(u.Pack.Files), func(file File) bool { return !needed[file.Path] })
	if _, err := u.manager.downloadFiles(ctx, files, staging, report); err != nil {
		return err
	}
	if err := u.Pack.extractOverrides(staging, func(path string) bool { return needed[path] }); err != nil {
		return err
	}
	if err := u.after.write(staging); err != nil {
		return err
	}
	if err := u.manager.exclusively(func() error { return u.publish(staging) }); err != nil {
		return err
	}
	u.manager.nameAddons(ctx, u.Instance)
	return nil
}

func (u Update) placed() map[string]bool {
	needed := map[string]bool{}
	for _, change := range u.Changes {
		if change.places() {
			needed[change.Path] = true
		}
	}
	return needed
}

func (u Update) publish(staging string) error {
	current, err := u.decide()
	if err != nil {
		return err
	}
	if !slices.EqualFunc(current, u.Changes, Change.equals) {
		return ChangedError{Name: u.Instance}
	}
	metadata, err := u.manager.library.WithModpack(u.Instance, u.Pack.imported())
	if err != nil {
		return err
	}
	revision := addon.Revision{Change: history.Change{
		Summary:   history.Summary{Action: history.UpdateModpack, Subjects: []string{u.Pack.Name, u.Installed.Version, u.Pack.Version}},
		Documents: []history.Document{metadata},
	}}
	for _, change := range u.Changes {
		change.addTo(&revision, staging)
	}
	if err := u.replaceBaseline(&revision, staging); err != nil {
		return err
	}
	return u.manager.addons.Revise(u.Instance, revision)
}

func (u Update) replaceBaseline(revision *addon.Revision, staging string) error {
	old, err := hashAt(filepath.Join(u.manager.directory(u.Instance), baselineFile))
	if err != nil {
		return err
	}
	if old != "" {
		revision.Removed = append(revision.Removed, baselineFile)
	}
	source := filepath.Join(staging, baselineFile)
	hash, err := hashAt(source)
	revision.Placed = append(revision.Placed, history.Placement{Source: source, Path: baselineFile, SHA512: hash})
	return err
}
