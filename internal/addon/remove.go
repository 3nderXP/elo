package addon

import (
	"os"
	"slices"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/lineup"
)

// Removal is a checked removal that waits for the user's confirmation.
type Removal struct {
	// Record has only a file when Elo does not manage it.
	Record Record
	// Dependents may stop working without the addon.
	Dependents []Record
	// Unused leaves together, because nothing else needs it.
	Unused []Record
	// Kept has what the addon needed and stays.
	Kept []KeptAddon
	// Unverified has the names of the mods whose requirements are not known, which may need
	// something that leaves.
	Unverified []string
	// acceptsChanges is true when the user pointed to the file itself.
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
	return m.planRemoval(name, false, func(registered registry) (Record, bool) {
		return registered.findByName(source, idOrSlug)
	}, NotInstalledError{Text: string(NewKey(source, idOrSlug))})
}

// PlanRecordRemoval is PlanRemoval for an addon that is already known.
func (m Manager) PlanRecordRemoval(name instance.Name, key Key) (Removal, error) {
	return m.planRemoval(name, false, func(registered registry) (Record, bool) {
		return registered.find(key)
	}, NotInstalledError{Text: string(key)})
}

// PlanFileRemoval accepts a file with any content, managed or not.
func (m Manager) PlanFileRemoval(name instance.Name, file File) (Removal, error) {
	return m.planRemoval(name, true, func(registered registry) (Record, bool) {
		record, managed := registered.findByFile(file)
		if !managed {
			record = Record{Name: file.Name, File: file}
		}
		return record, true
	}, nil)
}

func (m Manager) planRemoval(name instance.Name, acceptsChanges bool, choose func(registry) (Record, bool), missing error) (Removal, error) {
	state, err := m.inspect(name)
	if err != nil {
		return Removal{}, err
	}
	record, found := choose(state.registered)
	if !found {
		return Removal{}, missing
	}
	planned := Removal{Record: record, acceptsChanges: acceptsChanges, instance: name, manager: m}
	if err := planned.check(); err != nil {
		return planned, err
	}
	planned.Dependents = state.dependentsOf(record)
	planned.findUnused(state)
	return planned, nil
}

// dependentsOf joins what the providers and the files say. A mod may bring what another
// one needs without being named as its dependency.
func (i inspection) dependentsOf(record Record) []Record {
	var dependents []Record
	for _, other := range i.registered.records {
		if record.Key != "" && other.Key != record.Key && slices.Contains(other.Dependencies, record.Key) {
			dependents = append(dependents, other)
		}
	}
	// What is off may hide that something is missing, and may be who misses it.
	lost := slices.Concat(i.mods.NewIn(i.mods.Without(memberID(record))), i.everyone.NewIn(i.everyone.Without(memberID(record))))
	for _, problem := range lost {
		other, known := i.find(problem.Member.ID)
		isListed := slices.ContainsFunc(dependents, func(listed Record) bool { return memberID(listed) == memberID(other) })
		if problem.Kind == lineup.Missing && known && !isListed {
			dependents = append(dependents, other)
		}
	}
	return dependents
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
	remaining := state
	remaining.registered.records = slices.DeleteFunc(slices.Clone(state.registered.records), func(record Record) bool {
		return record.Key == r.Record.Key
	})
	remaining.external = slices.DeleteFunc(slices.Clone(state.external), func(record Record) bool {
		return memberID(record) == memberID(r.Record)
	})
	remaining.mods, remaining.everyone = state.mods.Without(memberID(r.Record)), state.everyone.Without(memberID(r.Record))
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
	for _, key := range r.Record.Dependencies {
		record, managed := remaining.registered.find(key)
		if !managed || slices.Contains(keysOf(r.Unused), key) {
			continue
		}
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

// KeepingDependencies returns a removal of the addon alone.
func (r Removal) KeepingDependencies() Removal {
	r.Unused, r.Kept, r.Unverified = nil, nil, nil
	return r
}

func (r Removal) check() error {
	directory := r.manager.directory(r.instance)
	if r.acceptsChanges {
		return requireRegular(r.Record.File, directory)
	}
	return checkRemovable(r.Record, directory)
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
			return ChangedError{File: r.Record.File}
		}
		registered, err := r.manager.registry(r.instance)
		if err != nil {
			return err
		}
		return r.manager.takeOut(r.instance, registered, append([]Record{r.Record}, r.Unused...))
	})
}

func (r Removal) planAgain() (Removal, error) {
	return r.manager.planRemoval(r.instance, r.acceptsChanges, func(registered registry) (Record, bool) {
		if record, managed := registered.findByFile(r.Record.File); managed {
			return record, true
		}
		return Record{Name: r.Record.File.Name, File: r.Record.File}, true
	}, nil)
}

func (r Removal) isSame(other Removal) bool {
	return r.Record.Key == other.Record.Key && r.Record.File == other.Record.File && r.Record.SHA512 == other.Record.SHA512 &&
		slices.Equal(idsOf(r.Dependents), idsOf(other.Dependents)) && slices.Equal(idsOf(r.Unused), idsOf(other.Unused))
}

func idsOf(records []Record) []string {
	ids := make([]string, len(records))
	for i, record := range records {
		ids[i] = memberID(record)
	}
	return ids
}
