package replica

import (
	"strconv"
	"strings"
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
	for i := range max(strings.Count(first, "."), strings.Count(second, ".")) + 1 {
		if difference := numberAt(first, i) - numberAt(second, i); difference != 0 {
			return difference
		}
	}
	return 0
}

func sharesBeginning(first, second string, count int) bool {
	for i := range count {
		if numberAt(first, i) != numberAt(second, i) {
			return false
		}
	}
	return true
}

// numberAt is 0 for what is missing, because 1.21 and 1.21.0 are the same version.
func numberAt(version string, position int) int {
	version, _, _ = strings.Cut(version, "-")
	version, _, _ = strings.Cut(version, "+")
	parts := strings.Split(version, ".")
	if position >= len(parts) {
		return 0
	}
	number, _ := strconv.Atoi(parts[position])
	return number
}
