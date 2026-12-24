package instance

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Target is the game that the content of an instance was made for.
type Target struct {
	Version MinecraftVersion
	Loader  Loader
}

func (t Target) String() string {
	return "Minecraft " + string(t.Version) + " (" + string(t.Loader) + ")"
}

// Accepts tells whether content for another target can be added. What is unknown
// accepts anything.
func (t Target) Accepts(other Target) bool {
	return (t.Version == UnknownVersion || t.Version == other.Version) &&
		(t.Loader == UnknownLoader || t.Loader == other.Loader)
}

// Relation tells what a change of version means.
type Relation string

const (
	Same      Relation = "same"
	Upgrade   Relation = "upgrade"
	Downgrade Relation = "downgrade"
	// Different is for versions without an order, such as snapshots.
	Different Relation = "change"
)

// Check refuses what cannot be a version. Snapshots have names of any kind.
func (v MinecraftVersion) Check() error {
	if v == "" || strings.ContainsFunc(string(v), unicode.IsSpace) || strings.ContainsFunc(string(v), unicode.IsControl) {
		return InvalidVersionError{}
	}
	return nil
}

func (v MinecraftVersion) RelationTo(next MinecraftVersion) Relation {
	if v == next {
		return Same
	}
	current, currentIsNumeric := v.numbers()
	target, targetIsNumeric := next.numbers()
	if !currentIsNumeric || !targetIsNumeric {
		return Different
	}
	return map[int]Relation{-1: Upgrade, 0: Same, 1: Downgrade}[slices.Compare(current, target)]
}

// numbers ignores the zeros at the end, because 1.21 and 1.21.0 are the same version.
func (v MinecraftVersion) numbers() (numbers []int, isNumeric bool) {
	for part := range strings.SplitSeq(string(v), ".") {
		number, err := strconv.ParseUint(part, 10, 31)
		if err != nil {
			return nil, false
		}
		numbers = append(numbers, int(number))
	}
	for len(numbers) > 0 && numbers[len(numbers)-1] == 0 {
		numbers = numbers[:len(numbers)-1]
	}
	return numbers, true
}
