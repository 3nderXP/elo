package addon

import (
	"os"
	"slices"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/lineup"
)

// Removal is a checked removal that waits for the user's confirmation.
type Removal struct {
	// Records is what the user chose. It has only a file for what Elo does not manage.
	Records []Record
	// Dependents may stop working without them.
	Dependents []Record
	// Unused leaves together, because nothing else needs it.
	Unused []Record
	// Kept has what they needed and stays.
	Kept []KeptAddon
	// Unverified has the names of the mods whose requirements are not known, which may need
	// something that leaves.
	Unverified []string
	// acceptsChanges is true when the user pointed to the files themselves.
	acceptsChanges bool
	instance       instance.Name
	manager        Manager
}

// KeptAddon tells why an addon stays. Without users or a problem, it is there for itself.
type KeptAddon struct {
	Record  Record
	UsedBy  []string
	Problem error
}

// PlanRemoval refuses a file that the user modified. One that is already gone only
// leaves the registry.
func (m Manager) PlanRemoval(name instance.Name, provider, idOrSlug string) (Removal, error) {
	source, _, err := m.provider(provider)
	if err != nil {
		return Removal{}, err
	}
	return m.planRemoval(name, false, func(state inspection) ([]Record, error) {
		return onlyWhenFound(NewKey(source, idOrSlug))(state.registered.findByName(source, idOrSlug))
	})
}

// PlanRecordRemoval is PlanRemoval for an addon that is already known.
func (m Manager) PlanRecordRemoval(name instance.Name, key Key) (Removal, error) {
	return m.planRemoval(name, false, func(state inspection) ([]Record, error) {
		return onlyWhenFound(key)(state.registered.find(key))
	})
}

func onlyWhenFound(wanted Key) func(Record, bool) ([]Record, error) {
	return func(record Record, found bool) ([]Record, error) {
		if !found {
			return nil, NotInstalledError{Text: string(wanted)}
		}
		return []Record{record}, nil
	}
}

// PlanFileRemoval accepts files with any content, managed or not. They leave together, and come
// back together when the user undoes it.
func (m Manager) PlanFileRemoval(name instance.Name, files ...File) (Removal, error) {
	return m.planRemoval(name, true, func(state inspection) ([]Record, error) { return state.pointedAt(files) })
}

func (m Manager) planRemoval(name instance.Name, acceptsChanges bool, choose func(inspection) ([]Record, error)) (Removal, error) {
	state, err := m.inspect(name)
	if err != nil {
		return Removal{}, err
	}
	planned := Removal{acceptsChanges: acceptsChanges, instance: name, manager: m}
	if planned.Records, err = choose(state); err != nil {
		return planned, err
	}
	if err := planned.check(); err != nil {
		return planned, err
	}
	planned.Dependents = state.dependentsOf(planned.Records)
	planned.findUnused(state)
	return planned, nil
}

// dependentsOf joins what the providers and the files say. A mod may bring what another
// one needs without being named as its dependency.
func (i inspection) dependentsOf(leaving []Record) []Record {
	keys, left := keysOf(leaving), i.without(leaving)
	var dependents []Record
	for _, other := range left.registered.records {
		if slices.ContainsFunc(other.Dependencies, func(key Key) bool { return slices.Contains(keys, key) }) {
			dependents = append(dependents, other)
		}
	}
	// What is off may hide that something is missing, and may be who misses it.
	for _, problem := range slices.Concat(i.mods.NewIn(left.mods), i.everyone.NewIn(left.everyone)) {
		other, known := left.find(problem.Member.ID)
		isListed := slices.ContainsFunc(dependents, func(listed Record) bool { return memberID(listed) == memberID(other) })
		if problem.Kind == lineup.Missing && known && !isListed {
			dependents = append(dependents, other)
		}
	}
	return dependents
}

// without is the instance after something leaves it.
func (i inspection) without(leaving []Record) inspection {
	ids := idsOf(leaving)
	isLeaving := func(record Record) bool { return slices.Contains(ids, memberID(record)) }
	i.registered.records = slices.DeleteFunc(slices.Clone(i.registered.records), isLeaving)
	i.external = slices.DeleteFunc(slices.Clone(i.external), isLeaving)
	for _, id := range ids {
		i.mods, i.everyone = i.mods.Without(id), i.everyone.Without(id)
	}
	return i
}

func (i inspection) find(memberIDText string) (Record, bool) {
	if record, managed := i.registered.find(Key(memberIDText)); managed {
		return record, true
	}
	at := slices.IndexFunc(i.external, func(record Record) bool { return memberID(record) == memberIDText })
	if at < 0 {
		return Record{}, false
	}
	return i.external[at], true
}

// findUnused looks only at what became unused now. A cleanup finds the rest.
func (r *Removal) findUnused(state inspection) {
	before, _ := state.removableOrphans(state.registered)
	remaining := state.without(r.Records)
	after, _ := remaining.removableOrphans(remaining.registered)
	for _, orphan := range after {
		if !slices.Contains(keysOf(before), orphan.Key) {
			r.Unused = append(r.Unused, orphan)
		}
	}
	r.explainKept(remaining)
	if len(r.Unused) > 0 {
		r.Unverified = remaining.unverified()
	}
}

func (r *Removal) explainKept(remaining inspection) {
	needed := needsIn(remaining.registered, remaining.everyone)
	told := keysOf(r.Unused)
	for _, key := range dependenciesOf(r.Records) {
		record, managed := remaining.registered.find(key)
		if !managed || slices.Contains(told, key) {
			continue
		}
		told = append(told, key)
		kept := KeptAddon{Record: record}
		for _, user := range needed.usersOf(record) {
			if other, known := remaining.find(user); known && !slices.Contains(keysOf(r.Unused), other.Key) {
				kept.UsedBy = append(kept.UsedBy, other.Name)
			}
		}
		if len(kept.UsedBy) == 0 && !record.isWanted() {
			kept.Problem = checkRemovable(record, remaining.directory)
		}
		r.Kept = append(r.Kept, kept)
	}
}

func dependenciesOf(records []Record) []Key {
	var keys []Key
	for _, record := range records {
		keys = append(keys, record.Dependencies...)
	}
	return keys
}

// unverified ignores addons whose provider told what they need.
func (i inspection) unverified() []string {
	var names []string
	for _, record := range slices.Concat(i.registered.records, i.external) {
		if record.File.Type == Mod && record.isPresent(i.directory) && !record.knowsDependencies && !i.everyone.Knows(memberID(record)) {
			names = append(names, record.Name)
		}
	}
	return names
}

// KeepingDependencies returns a removal of only what the user chose.
func (r Removal) KeepingDependencies() Removal {
	r.Unused, r.Kept, r.Unverified = nil, nil, nil
	return r
}

func (r Removal) check() error {
	// What the user points to was already found, with any content.
	if r.acceptsChanges {
		return nil
	}
	for _, record := range r.Records {
		if err := checkRemovable(record, r.manager.directory(r.instance)); err != nil {
			return err
		}
	}
	return nil
}

// checkRemovable accepts only a file that Elo can get again, or one that is gone.
func checkRemovable(record Record, directory string) error {
	if !record.File.isValid() {
		return InvalidRegistryError{Key: record.Key}
	}
	path := record.File.in(directory)
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		return nil
	}
	if err := requireRegular(record.File, directory); err != nil {
		return err
	}
	hash, err := hashFile(path)
	if err != nil {
		return err
	}
	if hash != record.SHA512 {
		return ModifiedError{File: record.File}
	}
	return nil
}

func (r Removal) Apply() error {
	return r.manager.exclusively(func() error {
		current, err := r.planAgain()
		if err != nil {
			return err
		}
		if len(r.Unused) == 0 {
			current = current.KeepingDependencies()
		}
		// The user accepted to remove and to break only the addons of the question.
		if !r.isSame(current) {
			return ChangedError{File: r.Records[0].File}
		}
		registered, err := r.manager.registry(r.instance)
		if err != nil {
			return err
		}
		return r.manager.takeOut(r.instance, registered, slices.Concat(r.Records, r.Unused))
	})
}

func (r Removal) planAgain() (Removal, error) {
	return r.manager.planRemoval(r.instance, r.acceptsChanges, func(state inspection) ([]Record, error) {
		var files []File
		for _, record := range r.Records {
			files = append(files, record.File)
		}
		return state.pointedAt(files)
	})
}

func (r Removal) isSame(other Removal) bool {
	isUnchanged := func(first, second Record) bool {
		return first.Key == second.Key && first.File == second.File && first.SHA512 == second.SHA512
	}
	return slices.EqualFunc(r.Records, other.Records, isUnchanged) &&
		slices.Equal(idsOf(r.Dependents), idsOf(other.Dependents)) && slices.Equal(idsOf(r.Unused), idsOf(other.Unused))
}

func idsOf(records []Record) []string {
	ids := make([]string, len(records))
	for i, record := range records {
		ids[i] = memberID(record)
	}
	return ids
}
