package concept

import (
	"cmp"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
)

// The lists that can be sorted, as the index of the button of each one.
const (
	instanceOrder = iota
	addonOrder
	resultOrder
)

// way is one of the orders of a list.
type way[T any] struct {
	label   string
	compare func(first, second T) int
}

func sorted[T any](items []T, chosen way[T]) []T {
	arranged := slices.Clone(items)
	slices.SortStableFunc(arranged, chosen.compare)
	return arranged
}

func byName(first, second sampleAddon) int {
	return strings.Compare(strings.ToLower(first.name), strings.ToLower(second.name))
}

func (c *Concept) waysOfInstances() []way[instance] {
	text := c.text.Sorting
	return []way[instance]{
		{text.Used.Natural, func(first, second instance) int { return first.days - second.days }},
		{text.Name.Natural, func(first, second instance) int { return strings.Compare(first.name, second.name) }},
		{text.Name.Reversed, func(first, second instance) int { return strings.Compare(second.name, first.name) }},
		{text.Mods.Natural, func(first, second instance) int {
			return len(c.installed[second.name]) - len(c.installed[first.name])
		}},
	}
}

func (c *Concept) waysOfAddons() []way[sampleAddon] {
	text := c.text.Sorting
	kindOf := func(one sampleAddon) int { return slices.Index(kinds, one.kind) }
	isFine := func(one sampleAddon) int {
		return map[addon.State]int{addon.Missing: -2, addon.External: -1}[one.state]
	}
	return []way[sampleAddon]{
		{text.Name.Natural, byName},
		{text.Name.Reversed, func(first, second sampleAddon) int { return byName(second, first) }},
		{text.State.Natural, func(first, second sampleAddon) int {
			return cmp.Or(isFine(first)-isFine(second), byName(first, second))
		}},
		{text.Kind.Natural, func(first, second sampleAddon) int {
			return cmp.Or(kindOf(first)-kindOf(second), byName(first, second))
		}},
		{text.Size.Natural, func(first, second sampleAddon) int { return second.kilobytes - first.kilobytes }},
	}
}

func (c *Concept) waysOfResults() []way[sampleAddon] {
	text := c.text.Sorting
	return []way[sampleAddon]{
		{text.Relevance, func(sampleAddon, sampleAddon) int { return 0 }},
		{text.Downloads, func(first, second sampleAddon) int { return second.downloads - first.downloads }},
	}
}

func (c *Concept) wayOfInstances() way[instance] {
	return c.waysOfInstances()[c.list(orderRow(instanceOrder)).chosen()]
}

func (c *Concept) wayOfAddons() way[sampleAddon] {
	return c.waysOfAddons()[c.list(orderRow(addonOrder)).chosen()]
}

func (c *Concept) wayOfResults() way[sampleAddon] {
	return c.waysOfResults()[c.list(orderRow(resultOrder)).chosen()]
}

// orderRow is another list for each order, so each one keeps what was chosen in it.
func orderRow(order int) string {
	return []string{"order:instances", "order:addons", "order:results"}[order]
}

func labelsOf[T any](ways []way[T]) []string {
	labels := make([]string, len(ways))
	for i, one := range ways {
		labels[i] = one.label
	}
	return labels
}

func (c *Concept) orderLabels(order int) []string {
	return [][]string{labelsOf(c.waysOfInstances()), labelsOf(c.waysOfAddons()), labelsOf(c.waysOfResults())}[order]
}
