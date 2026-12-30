package tui

import (
	"cmp"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/i18n"
)

// way is one way to sort a list. Its id goes in the settings.
type way[T any] struct {
	id, label string
	compare   func(first, second T) int
}

func bothWays[T any](id string, labels i18n.BothWays, compare func(first, second T) int) []way[T] {
	reversed := func(first, second T) int { return compare(second, first) }
	return []way[T]{{id, labels.Natural, compare}, {id + "-reversed", labels.Reversed, reversed}}
}

// sorter has the ways to sort a list, and the one that the user chose. The first one is by
// name, and also decides what the others leave equal.
type sorter[T any] struct {
	ways   []way[T]
	chosen int
}

// use goes back to the first way when nobody knows the id.
func (s *sorter[T]) use(id string) {
	s.chosen = max(0, slices.IndexFunc(s.ways, func(one way[T]) bool { return one.id == id }))
}

func (s *sorter[T]) id() string { return s.ways[s.chosen].id }

func (s *sorter[T]) sort(items []T) []T {
	sorted := slices.Clone(items)
	slices.SortStableFunc(sorted, func(first, second T) int {
		return cmp.Or(s.ways[s.chosen].compare(first, second), s.ways[0].compare(first, second))
	})
	return sorted
}

func (s *sorter[T]) label() string { return s.ways[s.chosen].label }

// button has the criterion, and not its direction.
func (s *sorter[T]) button() button {
	criterion, _, _ := strings.Cut(s.label(), ":")
	return button{id: sortButton, symbol: orderSymbol, label: criterion}
}

// choice shows every way. The caller applies the chosen one.
func (s *sorter[T]) choice(apply func() response) choice {
	labels := make([]string, len(s.ways))
	for i, one := range s.ways {
		labels[i] = one.label
	}
	return choice{options: labels, chosen: s.chosen, choose: func(position int) response {
		s.chosen = position
		return apply()
	}}
}

func instanceSorter(text i18n.SortingMessages) sorter[listedInstance] {
	return sorter[listedInstance]{ways: slices.Concat(
		bothWays("name", text.Name, func(first, second listedInstance) int {
			return compareNames(string(first.Name), string(second.Name))
		}),
		bothWays("used", text.Used, func(first, second listedInstance) int { return second.UsedAt.Compare(first.UsedAt) }),
		bothWays("created", text.Created, func(first, second listedInstance) int { return second.CreatedAt.Compare(first.CreatedAt) }),
		bothWays("version", text.Version, func(first, second listedInstance) int {
			return second.MinecraftVersion.Compare(first.MinecraftVersion)
		}),
		bothWays("mods", text.Mods, func(first, second listedInstance) int { return cmp.Compare(second.contents.Mods, first.contents.Mods) }),
	)}
}

func addonSorter(text i18n.SortingMessages) sorter[addon.Installed] {
	return sorter[addon.Installed]{ways: slices.Concat(
		bothWays("name", text.Name, func(first, second addon.Installed) int { return compareNames(first.Name, second.Name) }),
		bothWays("date", text.Date, func(first, second addon.Installed) int { return second.ChangedAt.Compare(first.ChangedAt) }),
		bothWays("size", text.Size, func(first, second addon.Installed) int { return cmp.Compare(second.Size, first.Size) }),
		bothWays("kind", text.Kind, func(first, second addon.Installed) int {
			return cmp.Compare(slices.Index(kinds, first.File.Type), slices.Index(kinds, second.File.Type))
		}),
		bothWays("state", text.State, func(first, second addon.Installed) int {
			return cmp.Compare(urgency(first), urgency(second))
		}),
	)}
}

// urgency is lower for what needs the user.
func urgency(installed addon.Installed) int {
	states := []addon.State{addon.Missing, addon.Modified, addon.External, addon.Managed}
	if installed.State != addon.Missing && installed.File.IsOff() {
		return len(states)
	}
	return slices.Index(states, installed.State)
}

// resultSorter only has labels, because the provider sorts all of its results. It sorts one
// way only.
func resultSorter(text i18n.SortingMessages) sorter[addon.Result] {
	return sorter[addon.Result]{ways: []way[addon.Result]{
		{id: string(addon.ByRelevance), label: text.Relevance},
		{id: string(addon.ByDownloads), label: text.Downloads},
		{id: string(addon.ByFollowers), label: text.Followers},
		{id: string(addon.ByCreation), label: text.Newest},
		{id: string(addon.ByUpdate), label: text.Updated},
	}}
}

func compareNames(first, second string) int {
	return cmp.Or(strings.Compare(strings.ToLower(first), strings.ToLower(second)), strings.Compare(first, second))
}
