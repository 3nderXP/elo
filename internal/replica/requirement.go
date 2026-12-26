package replica

import (
	"strings"

	"github.com/3nderXP/elo/internal/instance"
)

// requirement tells which versions of the game a mod accepts.
type requirement func(version string) bool

// anyOf accepts what at least one of the alternatives accepts.
func anyOf(alternatives []requirement) requirement {
	return func(version string) bool {
		for _, accepts := range alternatives {
			if accepts(version) {
				return true
			}
		}
		return false
	}
}

// fabricRequirement reads predicates such as ">=1.20 <1.21", which are all necessary.
func fabricRequirement(text string) requirement {
	return func(version string) bool {
		for predicate := range strings.FieldsSeq(text) {
			if !acceptsPredicate(predicate, version) {
				return false
			}
		}
		return true
	}
}

func acceptsPredicate(predicate, version string) bool {
	limit := strings.TrimLeft(predicate, "<>=~^")
	order := compareVersions(version, limit)
	switch strings.TrimSuffix(predicate, limit) {
	case ">=":
		return order >= 0
	case "<=":
		return order <= 0
	case ">":
		return order > 0
	case "<":
		return order < 0
	case "~":
		return order >= 0 && sharesBeginning(version, limit, 2)
	case "^":
		return order >= 0 && sharesBeginning(version, limit, 1)
	}
	if fixed, isWildcard := beforeWildcard(limit); isWildcard {
		return sharesBeginning(version, limit, fixed)
	}
	return order == 0
}

// beforeWildcard counts the numbers before the "x" of "1.21.x".
func beforeWildcard(limit string) (count int, isWildcard bool) {
	for i, part := range strings.Split(limit, ".") {
		if part == "x" || part == "X" || part == "*" {
			return i, true
		}
	}
	return 0, false
}

// forgeRequirement reads a range such as "[1.20,1.21)". A version alone is a minimum.
func forgeRequirement(text string) requirement {
	return func(version string) bool {
		if !strings.ContainsAny(text, "[(") {
			return compareVersions(version, text) >= 0
		}
		lowest, highest, isRange := strings.Cut(strings.Trim(text, "[]() "), ",")
		if !isRange {
			return compareVersions(version, lowest) == 0
		}
		lowest, highest = strings.TrimSpace(lowest), strings.TrimSpace(highest)
		above, below := compareVersions(version, lowest), compareVersions(version, highest)
		isAbove := lowest == "" || above > 0 || above == 0 && strings.HasPrefix(text, "[")
		isBelow := highest == "" || below < 0 || below == 0 && strings.HasSuffix(text, "]")
		return isAbove && isBelow
	}
}

func compareVersions(first, second string) int {
	return instance.MinecraftVersion(first).Compare(instance.MinecraftVersion(second))
}

func sharesBeginning(first, second string, count int) bool {
	for i := range count {
		if instance.MinecraftVersion(first).Number(i) != instance.MinecraftVersion(second).Number(i) {
			return false
		}
	}
	return true
}
