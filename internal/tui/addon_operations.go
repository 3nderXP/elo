package tui

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/explain"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/lineup"
)

// found answers a search. The request tells which one, because a newer may be waiting.
type found struct {
	request     int
	recommended []addon.Result
	page        addon.Page
	problem     error
}

func (f found) results() []addon.Result { return slices.Concat(f.recommended, f.page.Results) }

func (o operations) search(request int, search addon.Search) tea.Cmd {
	return func() tea.Msg {
		answer := found{request: request}
		var asking sync.WaitGroup
		asking.Go(func() { answer.recommended = o.recommend(search) })
		answer.page, answer.problem = o.core.Addons.Search(context.Background(), search)
		asking.Wait()
		return answer
	}
}

// recommend returns nothing as soon as the user looks for something. A failure is not told, because the
// search answers without it.
func (o operations) recommend(search addon.Search) []addon.Result {
	isLooking := search.Text != "" || search.Order != addon.ByRelevance || search.Offset > 0
	if isLooking || len(o.core.Recommended) == 0 {
		return nil
	}
	search.Only = o.core.Recommended
	// A modpack makes an instance of its own, so the chosen one does not matter.
	search.AnyVersion = search.AnyVersion || search.Type == addon.Modpack
	page, _ := o.core.Addons.Search(context.Background(), search)
	return page.Results
}

type (
	// prospectWatched comes after the user stayed at a result.
	prospectWatched struct{ prospect prospect }
	// outlookArrived has what was found, even where a part of it failed.
	outlookArrived struct {
		prospect prospect
		outlook  addon.Outlook
		problem  error
	}
)

func (o operations) foresee(of prospect, selected addon.Result) tea.Cmd {
	return func() tea.Msg {
		order := addon.Order{Instance: of.target, Addon: selected.ID, Provider: selected.Key.Provider()}
		outlook, err := o.core.Addons.Foresee(context.Background(), order)
		if _, isForAnother := errors.AsType[addon.NoCompatibleReleaseError](err); isForAnother && selected.Type == addon.Modpack {
			// It still makes an instance of its own.
			order.Instance = ""
			outlook, err = o.core.Addons.Foresee(context.Background(), order)
		}
		return outlookArrived{prospect: of, outlook: outlook, problem: err}
	}
}

func (o operations) install(order addon.Order) tea.Cmd {
	return func() tea.Msg {
		planned, err := o.core.Addons.PlanInstallation(o.work.context, order)
		if err != nil {
			return failed{problem: err}
		}
		if collisions := planned.Collisions(); len(collisions) > 0 {
			return failed{problem: addon.CollisionError{Files: collisions}}
		}
		if planned.IsInPlace() {
			return o.confirmInPlace(planned)
		}
		name := planned.Steps[0].Name
		apply := o.work.watch(func(ctx context.Context, report func(addon.Progress)) tea.Msg {
			if err := planned.Apply(ctx, report); err != nil {
				return failed{problem: err}
			}
			return finished{notice: o.text.Browser.Installed(name, string(order.Instance)), installed: keysOf(planned.Steps)}
		})
		return asked{
			title:       name,
			question:    o.installationQuestion(planned),
			accept:      o.text.Browser.Install,
			destructive: len(planned.Problems) > 0,
			apply:       apply,
		}
	}
}

func (o operations) installationQuestion(planned addon.Installation) string {
	name := string(planned.Instance)
	parts := append([]string{o.text.Browser.ConfirmInstall(name)}, o.describePlan(planned.Plan)...)
	if planned.LacksLoader() {
		parts = append(parts, "▲ "+o.text.Addons.LacksLoader(name))
	}
	if len(planned.Suggestions) > 0 {
		parts = append(parts, o.text.Updates.Suggestions(projectNames(planned.Suggestions)))
	}
	return strings.Join(parts, "\n\n")
}

func projectNames(projects []addon.Project) []string {
	names := make([]string, len(projects))
	for i, project := range projects {
		names[i] = project.Name
	}
	return names
}

// describePlan has what changes, what could not be checked, and what would not work.
func (o operations) describePlan(plan addon.Plan) []string {
	return append([]string{o.describeSteps(plan.Steps)}, o.describeRisks(plan.Problems, plan.Unverified)...)
}

func (o operations) describeRisks(problems []lineup.Problem, unverified []string) []string {
	var parts []string
	if len(unverified) > 0 {
		parts = append(parts, o.text.Updates.Unverified(unverified))
	}
	if len(problems) > 0 {
		parts = append(parts, "▲ "+o.text.Problems.WouldHave+"\n"+strings.Join(explain.Problems(problems, o.text.Problems), "\n"))
	}
	return parts
}

// confirmInPlace shows no progress, because there is nothing to download.
func (o operations) confirmInPlace(planned addon.Installation) tea.Msg {
	if err := planned.Apply(o.work.context, func(addon.Progress) {}); err != nil {
		return failed{problem: err}
	}
	requested, text := planned.Steps[0], o.text.Browser
	return finished{
		heading: text.AlreadyInstalled,
		notice:  text.InPlace(kindName(requested.File.Type, o.text), requested.Name, requested.ReleaseNumber, string(planned.Instance)),
	}
}

func keysOf(steps []addon.Step) []addon.Key {
	keys := make([]addon.Key, len(steps))
	for i, step := range steps {
		keys[i] = step.Key
	}
	return keys
}

func (o operations) describeSteps(steps []addon.Step) string {
	lines := make([]string, len(steps))
	for i, step := range steps {
		version := step.ReleaseNumber
		if step.Action == addon.Replace {
			version = cmp.Or(step.Previous.ReleaseNumber, "-") + " " + openSymbol + " " + version
		}
		lines[i] = step.Name + " " + version + " · " + explain.AddonAction(step.Action, o.text)
	}
	return strings.Join(lines, "\n")
}

// The question must not wait long for the provider. The files also tell what they need.
const patienceForDependencies = 5 * time.Second

// completeRecords fails only when the user gives up.
func (o operations) completeRecords(name instance.Name) error {
	ctx, cancel := context.WithTimeout(o.work.context, patienceForDependencies)
	defer cancel()
	_ = o.core.Addons.CompleteRecords(ctx, name)
	return o.work.context.Err()
}

func (o operations) removeAddon(name instance.Name, chosen addon.Installed) tea.Cmd {
	return func() tea.Msg {
		if err := o.completeRecords(name); err != nil {
			return failed{problem: err}
		}
		removal, err := o.planAddonRemoval(name, chosen)
		if err != nil {
			return failed{problem: err}
		}
		question := o.askToRemove(removal, o.text.Addons.Removed(chosen.Name))
		question.title, question.question = chosen.Name, o.removalQuestion(chosen, removal)
		return question
	}
}

// removeFiles removes the files of problems, which may not be managed, with a single question.
func (o operations) removeFiles(name instance.Name, files ...addon.File) tea.Cmd {
	return func() tea.Msg {
		chosen, err := o.installedIn(name, files)
		if err != nil {
			return failed{problem: err}
		}
		if len(chosen) == 1 {
			return o.removeAddon(name, chosen[0])()
		}
		if err := o.completeRecords(name); err != nil {
			return failed{problem: err}
		}
		removal, err := o.core.Addons.PlanFileRemoval(name, files...)
		if err != nil {
			return failed{problem: err}
		}
		names := explain.Names(removal.Records)
		question := o.askToRemove(removal, o.text.Addons.RemovedAll(names))
		question.title, question.question = string(name), o.groupQuestion(chosen, removal)
		return question
	}
}

func (o operations) installedIn(name instance.Name, files []addon.File) ([]addon.Installed, error) {
	installed, err := o.core.Addons.List(name)
	if err != nil {
		return nil, err
	}
	var chosen []addon.Installed
	for _, file := range files {
		at := slices.IndexFunc(installed, func(found addon.Installed) bool { return found.File == file })
		if at < 0 {
			return nil, addon.ChangedError{File: file}
		}
		chosen = append(chosen, installed[at])
	}
	return chosen, nil
}

func (o operations) askToRemove(removal addon.Removal, removed string) asked {
	remove := func(removal addon.Removal) tea.Cmd {
		notice := removed
		if len(removal.Unused) > 0 {
			notice += " " + o.text.Addons.RemovedTogether(explain.Names(removal.Unused))
		}
		return attempt(removal.Apply, notice+"\n"+o.text.Workshop.CanUndo)
	}
	question := asked{
		accept:      o.text.Interface.Remove,
		destructive: true,
		apply:       remove(removal),
	}
	if len(removal.Unused) > 0 {
		question.another = alternative{label: o.text.Workshop.OnlyThis, ask: remove(removal.KeepingDependencies())}
	}
	return question
}

// planAddonRemoval points to the file only when the question tells that its content
// cannot be downloaded again.
func (o operations) planAddonRemoval(name instance.Name, chosen addon.Installed) (addon.Removal, error) {
	if chosen.State == addon.Modified || chosen.State == addon.External {
		return o.core.Addons.PlanFileRemoval(name, chosen.File)
	}
	return o.core.Addons.PlanRecordRemoval(name, chosen.Key)
}

func (o operations) removalQuestion(chosen addon.Installed, removal addon.Removal) string {
	parts := []string{o.text.Addons.ConfirmRemoval(chosen.Name)}
	switch {
	case chosen.State == addon.Modified:
		parts = append(parts, o.text.Workshop.ModifiedWarning)
	case isOnlyCopy(chosen):
		parts = append(parts, o.text.Workshop.OnlyCopyWarning)
	}
	return strings.Join(append(parts, o.describeRemoval(removal)...), "\n\n")
}

func (o operations) groupQuestion(chosen []addon.Installed, removal addon.Removal) string {
	var onlyCopies []string
	for _, one := range chosen {
		if one.State == addon.Modified || isOnlyCopy(one) {
			onlyCopies = append(onlyCopies, one.Name)
		}
	}
	parts := []string{o.text.Addons.ConfirmRemovalOf(explain.Names(removal.Records))}
	if len(onlyCopies) > 0 {
		parts = append(parts, "▲ "+o.text.Addons.OnlyCopies(onlyCopies))
	}
	return strings.Join(append(parts, o.describeRemoval(removal)...), "\n\n")
}

// isOnlyCopy tells that no provider has the file.
func isOnlyCopy(chosen addon.Installed) bool {
	return chosen.State == addon.External || (chosen.State == addon.Managed && chosen.Key.IsLocal())
}

// describeRemoval has what stops working, and what leaves together or stays.
func (o operations) describeRemoval(removal addon.Removal) []string {
	text := o.text.Addons
	var parts []string
	if len(removal.Dependents) > 0 {
		names := strings.Join(explain.Names(removal.Records), ", ")
		parts = append(parts, "▲ "+text.Dependents(names)+"\n"+namesOf(removal.Dependents))
	}
	parts = append(parts, explain.Dependencies(removal, o.text)...)
	if len(removal.Unverified) > 0 {
		parts = append(parts, "▲ "+text.MayNeed(removal.Unverified))
	}
	return parts
}

func namesOf(records []addon.Record) string { return strings.Join(explain.Names(records), "\n") }

func (o operations) cleanUp(name instance.Name) tea.Cmd {
	return func() tea.Msg {
		cleanup, err := o.planCleanup(o.work.context, name)
		if err != nil {
			return failed{problem: err}
		}
		if len(cleanup.Orphans) == 0 {
			return finished{notice: cmp.Or(o.keptOrphans(cleanup), o.text.Addons.NoOrphans)}
		}
		return o.cleanupQuestion(cleanup)
	}
}

func (o operations) planCleanup(ctx context.Context, name instance.Name) (addon.Cleanup, error) {
	if err := o.core.Addons.CompleteRecords(ctx, name); err != nil {
		return addon.Cleanup{}, err
	}
	return o.core.Addons.PlanCleanup(name)
}

// keptOrphans tells why some unused addons stay.
func (o operations) keptOrphans(cleanup addon.Cleanup) string {
	lines := make([]string, len(cleanup.Kept))
	for i, reason := range cleanup.Kept {
		lines[i] = o.text.Addons.KeptOrphan(explain.Error(reason, o.text))
	}
	return strings.Join(lines, "\n")
}

func (o operations) cleanupQuestion(cleanup addon.Cleanup) asked {
	question := o.text.Addons.Orphans + "\n" + namesOf(cleanup.Orphans)
	if kept := o.keptOrphans(cleanup); kept != "" {
		question += "\n\n" + kept
	}
	return asked{
		title:       o.text.Workshop.CleanUp,
		question:    question,
		accept:      o.text.Interface.Remove,
		destructive: true,
		apply: func() tea.Msg {
			removed, err := cleanup.Apply()
			if err != nil {
				return failed{problem: err}
			}
			return finished{notice: o.text.Addons.OrphansRemoved(removed)}
		},
	}
}

func (o operations) adopt(name instance.Name, file addon.File) tea.Cmd {
	return func() tea.Msg {
		adoption, err := o.core.Addons.PlanAdoption(o.work.context, name, file)
		if err != nil {
			return failed{problem: err}
		}
		return asked{
			title:    file.Name,
			question: o.text.Workshop.ConfirmAdoption,
			accept:   o.text.Workshop.Adopt,
			apply:    attempt(adoption.Apply, o.text.Addons.Adopted(file.Name)),
		}
	}
}
