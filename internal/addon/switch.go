package addon

import (
	"context"
	"slices"

	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/lineup"
)

// PlanTurningOff keeps files in the instance without the game opening them. What stops working
// without them is turned off too. A file that the user changed, or that Elo does not manage, is
// accepted, because only its name changes.
func (m Manager) PlanTurningOff(name instance.Name, files ...File) (Plan, error) {
	state, err := m.inspect(name)
	if err != nil {
		return Plan{}, err
	}
	records, err := state.pointedAt(files)
	if err != nil {
		return Plan{}, err
	}
	records = slices.DeleteFunc(records, func(record Record) bool { return record.File.IsOff() })
	planned := Plan{Instance: name, action: history.TurnOff, manager: m}
	left := state.mods
	for i, record := range slices.Concat(records, state.stoppingWith(records)) {
		left = left.Without(memberID(record))
		step := Step{Record: record.turnedOff(""), Previous: record, Action: TurnOff, IsRequested: i < len(records)}
		if err := step.refuseTakenName(state.directory); err != nil {
			return Plan{}, err
		}
		planned.Steps = append(planned.Steps, step)
	}
	planned.Problems = state.mods.NewIn(left)
	return planned, nil
}

func (s *Step) refuseTakenName(directory string) error {
	free, err := s.hasFreeName(directory)
	if err == nil && !free {
		s.Action = Collide
	}
	return err
}

// Installed finds an addon that Elo manages in an instance.
func (m Manager) Installed(name instance.Name, provider, idOrSlug string) (Record, error) {
	source, _, err := m.provider(provider)
	if err != nil {
		return Record{}, err
	}
	registered, err := m.registry(name)
	if err != nil {
		return Record{}, err
	}
	record, found := registered.findByName(source, idOrSlug)
	if !found {
		return Record{}, NotInstalledError{Text: string(NewKey(source, idOrSlug))}
	}
	return record, nil
}

func (i inspection) pointedAt(files []File) ([]Record, error) {
	var records []Record
	for _, file := range files {
		record, err := recordAt(i.registered, i.external, file, i.directory)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, nil
}

// recordAt also accepts an addon that Elo manages and whose file is gone.
func recordAt(registered registry, external []Record, file File, directory string) (Record, error) {
	if record, managed := registered.findByFile(file); managed && file.isValid() && !exists(file.in(directory)) {
		return record, nil
	}
	if err := requireRegular(file, directory); err != nil {
		return Record{}, err
	}
	if record, managed := registered.findByFile(file); managed {
		return record, nil
	}
	at := slices.IndexFunc(external, func(record Record) bool { return record.File == file })
	if at < 0 {
		return Record{Name: file.Name, File: file}, nil
	}
	return external[at], nil
}

// stoppingWith follows who needs what the game will not open anymore, until nobody is left.
func (i inspection) stoppingWith(records []Record) []Record {
	stopping := slices.Clone(records)
	for {
		next := i.nextStopping(stopping)
		if len(next) == 0 {
			return stopping[len(records):]
		}
		stopping = append(stopping, next...)
	}
}

func (i inspection) nextStopping(stopping []Record) []Record {
	left, stopped := i.mods, idsOf(stopping)
	for _, id := range stopped {
		left = left.Without(id)
	}
	var next []Record
	add := func(record Record) {
		if !slices.Contains(stopped, memberID(record)) {
			next, stopped = append(next, record), append(stopped, memberID(record))
		}
	}
	for _, problem := range i.mods.NewIn(left) {
		if record, known := i.find(problem.Member.ID); known && problem.Kind == lineup.Missing {
			add(record)
		}
	}
	keys := keysOf(stopping)
	for _, record := range i.registered.records {
		// The provider may name something that the file brings, so the file itself counts more.
		if !record.isPlaying(i.directory) || i.mods.Knows(memberID(record)) {
			continue
		}
		if slices.ContainsFunc(record.Dependencies, func(key Key) bool { return slices.Contains(keys, key) }) {
			add(record)
		}
	}
	return next
}

// PlanTurningOn also turns on what the addons need. One that had nothing for the version of the
// game gets a release for it, if there is one now.
func (m Manager) PlanTurningOn(ctx context.Context, name instance.Name, files ...File) (Plan, error) {
	planned, target, err := m.newPlanner(name, "")
	if err != nil {
		return Plan{}, err
	}
	for _, file := range files {
		record, err := recordAt(planned.registered, planned.external, file, planned.directory)
		if err != nil {
			return Plan{}, err
		}
		if !record.File.IsOff() {
			continue
		}
		if err := planned.wake(ctx, record, Chosen); err != nil {
			return Plan{}, err
		}
	}
	// Without a download, it also works without internet.
	if slices.ContainsFunc(planned.steps, Step.isDownloaded) {
		if err := planned.settle(ctx); err != nil {
			return Plan{}, err
		}
	}
	return planned.result(m, target, history.TurnOn), nil
}

// wake plans to turn on an addon that is off.
func (p *planner) wake(ctx context.Context, record Record, origin Origin) error {
	key := Key(memberID(record))
	if p.visited[key] {
		return nil
	}
	if !p.isForAnotherGame(record) {
		return p.turnOn(ctx, record, origin)
	}
	source, err := p.sources.find(record.Key.Provider())
	if err != nil {
		return err
	}
	_, releases, err := p.newestFor(ctx, source, record)
	if err != nil && !isMissing(err) {
		return err
	}
	if len(releases) == 0 {
		p.unsupported = append(p.unsupported, record.Name)
		return p.turnOn(ctx, record, origin)
	}
	if releases[0].ID == record.ReleaseID {
		return p.turnOn(ctx, record, origin)
	}
	record.Origin = strongest(record.Origin, origin)
	return p.replace(ctx, record, releases[0], origin == Chosen)
}

// isForAnotherGame leaves out what no provider can answer about.
func (p *planner) isForAnotherGame(record Record) bool {
	if record.Key == "" || record.Key.IsLocal() {
		return false
	}
	return record.IsWaiting() || slices.Contains(p.before.With(p.resting[memberID(record)]).Misplaced(), memberID(record))
}

func (p *planner) turnOn(ctx context.Context, record Record, origin Origin) error {
	key := Key(memberID(record))
	p.visited[key], p.changed[key] = true, true
	step := Step{Record: record.turnedOn(), Previous: record, Action: TurnOn, IsRequested: origin == Chosen}
	step.Origin = strongest(record.Origin, origin)
	if err := step.refuseTakenName(p.directory); err != nil {
		return err
	}
	p.steps = append(p.steps, step)
	if member, isMod := p.resting[memberID(record)]; isMod {
		p.after = p.after.With(member)
	}
	return p.wakeNeeded(ctx, record)
}

// wakeNeeded looks only at what is off. What is not in the instance is one of the problems of the
// plan.
func (p *planner) wakeNeeded(ctx context.Context, user Record) error {
	for _, record := range slices.Concat(p.registered.records, p.external) {
		if !record.File.IsOff() || !p.isNeededNow(user, record) {
			continue
		}
		if err := p.wake(ctx, record, Needed); err != nil {
			return err
		}
	}
	return nil
}

func (p *planner) isNeededNow(user, candidate Record) bool {
	if !p.after.Knows(memberID(user)) {
		return slices.Contains(user.Dependencies, candidate.Key)
	}
	member, isMod := p.resting[memberID(candidate)]
	return isMod && slices.ContainsFunc(p.after.With(member).NewIn(p.after), func(problem lineup.Problem) bool {
		return problem.Kind == lineup.Missing && problem.Member.ID == memberID(user)
	})
}
