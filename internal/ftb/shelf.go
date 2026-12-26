package ftb

import (
	"sync"
	"time"
)

// freshness is short, so a new version of a modpack is not missed.
const freshness = 5 * time.Minute

// shelf remembers the modpacks for a while. Going through a search and installing from it
// ask about the same ones many times.
type shelf struct {
	mutex sync.Mutex
	now   func() time.Time
	packs map[string]kept
}

type kept struct {
	pack pack
	at   time.Time
}

func newShelf(now func() time.Time) *shelf {
	return &shelf{now: now, packs: map[string]kept{}}
}

func (s *shelf) find(idOrSlug string) (pack, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	found, exists := s.packs[idOrSlug]
	return found.pack, exists && s.now().Sub(found.at) < freshness
}

func (s *shelf) keep(one pack) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	remembered := kept{pack: one, at: s.now()}
	s.packs[one.ID.String()], s.packs[one.Slug] = remembered, remembered
}
