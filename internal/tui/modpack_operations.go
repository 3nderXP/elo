package tui

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/modpack"
)

// packSource is a file on the disk or a project of a provider.
type packSource struct {
	file     string
	project  string
	provider string
	name     string // of the project
}

func sourceOf(chosen addon.Result) packSource {
	return packSource{project: chosen.ID, provider: chosen.Key.Provider(), name: chosen.Name}
}

type packOpening struct {
	source packSource
	target instance.Name
	plan   func(modpack.Pack) (modpack.Installation, error)
}

// openPack downloads the modpack if needed, and asks whether to install it.
func (o operations) openPack(ctx context.Context, opening packOpening, report func(addon.Progress)) tea.Msg {
	pack, discard, err := o.readPack(ctx, opening, report)
	o.work.discard = discard
	if err != nil {
		discard()
		return failed{problem: err}
	}
	planned, err := opening.plan(pack)
	return o.askToInstall(planned, discard, err)
}

func (o operations) readPack(ctx context.Context, opening packOpening, report func(addon.Progress)) (pack modpack.Pack, discard func(), err error) {
	source := opening.source
	if source.file != "" {
		pack, err = o.core.Modpacks.Open(source.file)
		return pack, func() {}, err
	}
	report(addon.Progress{Name: source.name, Total: 1})
	return o.core.Modpacks.Fetch(ctx, modpack.Order{Modpack: source.project, Provider: source.provider, Instance: opening.target})
}

// importPack creates an instance from a modpack.
func (o operations) importPack(nameText string, source packSource) tea.Cmd {
	return o.work.watch(func(ctx context.Context, report func(addon.Progress)) tea.Msg {
		name, err := instance.ParseName(nameText)
		if err != nil {
			return failed{problem: err}
		}
		// Checked before a download that may be long.
		if err := o.core.Library.CheckAvailable(name); err != nil {
			return failed{problem: err}
		}
		plan := func(pack modpack.Pack) (modpack.Installation, error) { return o.core.Modpacks.PlanImport(name, pack) }
		return o.openPack(ctx, packOpening{source: source, plan: plan}, report)
	})
}

// addPack installs a modpack in an existing instance.
func (o operations) addPack(name instance.Name, source packSource) tea.Cmd {
	return o.work.watch(func(ctx context.Context, report func(addon.Progress)) tea.Msg {
		plan := func(pack modpack.Pack) (modpack.Installation, error) {
			return o.core.Modpacks.PlanInstallation(name, pack)
		}
		return o.openPack(ctx, packOpening{source: source, target: name, plan: plan}, report)
	})
}

func (o operations) askToInstall(planned modpack.Installation, discard func(), err error) tea.Msg {
	if err != nil {
		discard()
		return failed{problem: err}
	}
	return asked{
		title:    planned.Pack.Name,
		question: o.describePack(planned),
		accept:   o.text.Browser.Install,
		dismiss:  func() tea.Msg { discard(); return nil },
		apply: o.work.watch(func(ctx context.Context, report func(addon.Progress)) tea.Msg {
			defer discard()
			if err := planned.Apply(ctx, report); err != nil {
				return failed{problem: err}
			}
			return finished{notice: o.packNotice(planned), created: planned.Name}
		}),
	}
}

func (o operations) describePack(planned modpack.Installation) string {
	pack, text := planned.Pack, o.text.Modpacks
	lines := []string{
		text.Confirm(string(planned.Name)),
		"",
		fmt.Sprintf("%s (%s)", pack.Name, pack.Version),
		pack.Target.String(),
		fmt.Sprintf("%s: %d", text.DownloadsLabel, planned.Downloads()),
	}
	if kept := explain.KeptByPack(planned, text); kept != "" {
		lines = append(lines, "", kept)
	}
	if extras := pack.Extras(); len(extras) > 0 {
		lines = append(lines, "", text.Extras(extras))
	}
	if len(pack.Ignored) > 0 {
		lines = append(lines, "", text.Ignored(pack.Ignored))
	}
	if !planned.IsEmpty {
		lines = append(lines, "", text.NotEmpty(string(planned.Name)))
	}
	return strings.Join(lines, "\n")
}

func (o operations) packNotice(planned modpack.Installation) string {
	notice, target := o.text.Modpacks.Installed(string(planned.Name)), planned.Pack.Target
	if target.Loader != instance.Vanilla {
		notice += "\n" + explain.LoaderOfModpack(target, "", o.text.Modpacks)
	}
	found, err := o.core.Library.Find(planned.Name)
	if err == nil && found.Active && len(planned.Pack.Extras()) > 0 {
		notice += "\n" + o.text.Modpacks.ActivateAgain(string(planned.Name))
	}
	if !planned.IsEmpty {
		notice += o.warningAfter(planned.Name)
	}
	return notice
}

// addonPolicy is what a change of version does with the addons.
type addonPolicy int

const (
	migrateAddons addonPolicy = iota
	migrateAndRemove
	keepAddons
)

func (o operations) changeVersion(name instance.Name, version instance.MinecraftVersion, policy addonPolicy) tea.Cmd {
	return func() tea.Msg {
		planned, err := o.core.Addons.PlanMigration(o.work.context, name, version)
		if err != nil {
			return failed{problem: err}
		}
		text := o.text.Migration
		relation := planned.From.RelationTo(version)
		if relation == instance.Same {
			return finished{notice: text.AlreadyThere(string(version))}
		}
		question := asked{
			title:    string(name),
			question: text.Warning(explain.Relation(relation, text), string(planned.From), string(version)),
			accept:   o.text.Workshop.ChangeVersion,
			apply: attempt(func() error { return o.core.Addons.ChangeVersion(name, version) },
				text.OnlyVersionChanged(string(version))),
		}
		if policy != keepAddons {
			parts := slices.Concat([]string{o.describeMigration(planned), question.question}, o.whatLeaves(planned, policy),
				o.describeRisks(planned.Problems, planned.Unverified))
			parts = append(parts, explain.MigrationQuestion(planned, policy == migrateAndRemove, text))
			question.question = strings.Join(parts, "\n\n")
			question.destructive = policy == migrateAndRemove || len(planned.Problems) > 0
			question.apply = o.migrate(planned, policy == migrateAndRemove)
		}
		return question
	}
}

// whatLeaves tells what the game will not open anymore.
func (o operations) whatLeaves(planned addon.Migration, policy addonPolicy) []string {
	var parts []string
	leaving := planned.TurnedOff()
	if len(leaving) > 0 && policy == migrateAddons {
		parts = append(parts, o.text.Migration.TurnsOff(explain.Names(leaving), string(planned.To)))
	}
	if risk := explain.WorldRisk(leaving, o.text.Switch); risk != "" {
		parts = append(parts, "▲ "+risk)
	}
	return parts
}

func (o operations) migrate(planned addon.Migration, removeIncompatible bool) tea.Cmd {
	return o.work.watch(func(ctx context.Context, report func(addon.Progress)) tea.Msg {
		if err := planned.Apply(ctx, removeIncompatible, report); err != nil {
			return failed{problem: err}
		}
		notice := o.text.Migration.Migrated(string(planned.To)) + " " + o.text.Workshop.CanUndo
		return finished{notice: notice + o.warningAfter(planned.Instance)}
	})
}

// describeMigration groups the addons by what happens to them, because a modpack has
// hundreds.
func (o operations) describeMigration(planned addon.Migration) string {
	names := map[addon.Fate][]string{}
	var fates []addon.Fate
	for _, change := range planned.Changes {
		if !slices.Contains(fates, change.Fate) {
			fates = append(fates, change.Fate)
		}
		names[change.Fate] = append(names[change.Fate], cmp.Or(change.Current.Name, change.Current.File.Name))
	}
	if len(fates) == 0 {
		return o.text.Workshop.NoAddons
	}
	groups := make([]string, len(fates))
	for i, fate := range fates {
		groups[i] = fmt.Sprintf("%s (%d)\n%s", strings.ToUpper(explain.Fate(fate, o.text.Migration)),
			len(names[fate]), strings.Join(names[fate], ", "))
	}
	return strings.Join(groups, "\n\n")
}
