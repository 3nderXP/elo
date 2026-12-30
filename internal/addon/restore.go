package addon

import (
	"errors"

	"github.com/3nderXP/elo/internal/history"
	"github.com/3nderXP/elo/internal/storage"
)

// restorers undo the registry by whole records. Elo completes them with what the provider
// says after a change, so single lines would mix two versions of an addon.
var restorers = map[string]history.Restorer{registryFile: restoreRegistry}

// restoreRegistry keeps what the user decided later about an addon.
func restoreRegistry(before, after, current storage.Document) (storage.Document, error) {
	old, changed, now := registryFrom(before), registryFrom(after), registryFrom(current)
	var problems error
	for _, record := range changed.records {
		if _, existed := old.find(record.Key); !existed {
			problems = errors.Join(problems, now.remove(record.Key))
		}
	}
	for _, record := range old.records {
		next, stayed := changed.find(record.Key)
		if stayed && next.isLike(record) {
			continue
		}
		latest, _ := now.find(record.Key)
		problems = errors.Join(problems, now.put(record.restored(next, latest)))
	}
	return now.document, problems
}

func (r Record) hasFileOf(other Record) bool { return r.File == other.File && r.SHA512 == other.SHA512 }

func (r Record) isLike(other Record) bool {
	return r.hasFileOf(other) && r.Origin == other.Origin && r.IsPinned == other.IsPinned && r.OffFor == other.OffFor
}

// restored is the record from before the change, with the later choices of the user.
func (r Record) restored(next, latest Record) Record {
	restored := r
	if latest.hasFileOf(r) {
		restored = latest
		restored.Origin, restored.IsPinned, restored.OffFor = r.Origin, r.IsPinned, r.OffFor
	}
	if latest.Origin != next.Origin && latest.Key != "" {
		restored.Origin = latest.Origin
	}
	if latest.IsPinned != next.IsPinned && latest.Key != "" {
		restored.IsPinned = latest.IsPinned
	}
	return restored
}
