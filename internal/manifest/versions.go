package manifest

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// order compares two versions. It is not known when one of them does not follow the rules
// of the loader.
type order func(first, second string) (result int, isKnown bool)

// Compare orders the releases of the loaders. It is not known when one of them is not made of numbers.
func Compare(first, second string) (result int, isKnown bool) { return semanticOrder(first, second) }

// semantic is a version as Fabric and Quilt read it: any number of numbers, then what came
// before the release.
type semantic struct {
	numbers []int
	// early is nil in a release, and empty in the first version before it.
	early *string
}

func parseSemantic(text string) (semantic, bool) {
	text, _, _ = strings.Cut(text, "+")
	numbers, early, isEarly := strings.Cut(text, "-")
	var version semantic
	if isEarly {
		version.early = &early
	}
	for part := range strings.SplitSeq(numbers, ".") {
		number, err := strconv.ParseUint(part, 10, 31)
		if err != nil {
			return semantic{}, false
		}
		version.numbers = append(version.numbers, int(number))
	}
	return version, true
}

func semanticOrder(first, second string) (int, bool) {
	left, leftIsKnown := parseSemantic(first)
	right, rightIsKnown := parseSemantic(second)
	if !leftIsKnown || !rightIsKnown {
		return 0, false
	}
	return left.compare(right), true
}

func (s semantic) compare(other semantic) int {
	for i := range max(len(s.numbers), len(other.numbers)) {
		if result := cmp.Compare(s.number(i), other.number(i)); result != 0 {
			return result
		}
	}
	if s.early == nil || other.early == nil {
		return cmp.Compare(isRelease(s), isRelease(other))
	}
	return slices.CompareFunc(partsOf(*s.early), partsOf(*other.early), compareEarly)
}

func isRelease(version semantic) int {
	if version.early == nil {
		return 1
	}
	return 0
}

func (s semantic) number(position int) int {
	if position >= len(s.numbers) {
		return 0
	}
	return s.numbers[position]
}

func partsOf(early string) []string {
	return strings.FieldsFunc(early, func(character rune) bool { return character == '.' })
}

func compareEarly(first, second string) int {
	left, leftErr := strconv.Atoi(first)
	right, rightErr := strconv.Atoi(second)
	if leftErr == nil && rightErr == nil {
		return cmp.Compare(left, right)
	}
	if leftErr == nil {
		return -1
	}
	if rightErr == nil {
		return 1
	}
	return cmp.Compare(first, second)
}

// mavenPart is a piece of a version as Forge reads it.
type mavenPart struct {
	isAfterHyphen bool
	text          string
}

// mavenOrder follows "Version Order Specification" in https://maven.apache.org/pom.html.
func mavenOrder(first, second string) (int, bool) {
	left, right := mavenParts(first), mavenParts(second)
	for i := range max(len(left), len(right)) {
		if result := compareMaven(partAt(left, right, i), partAt(right, left, i)); result != 0 {
			return result, true
		}
	}
	return 0, true
}

// partAt completes the shorter version with what means nothing.
func partAt(parts, other []mavenPart, position int) mavenPart {
	if position < len(parts) {
		return parts[position]
	}
	if other[position].isAfterHyphen || !other[position].isNumber() {
		return mavenPart{isAfterHyphen: true}
	}
	return mavenPart{text: "0"}
}

func mavenParts(version string) []mavenPart {
	var parts []mavenPart
	var text strings.Builder
	isAfterHyphen := false
	finish := func(next bool) {
		parts = append(parts, mavenPart{isAfterHyphen: isAfterHyphen, text: text.String()})
		text.Reset()
		isAfterHyphen = next
	}
	var previous rune
	for _, character := range strings.ToLower(version) {
		if character == '.' || character == '-' {
			finish(character == '-')
			previous = 0
			continue
		}
		if previous != 0 && unicode.IsDigit(previous) != unicode.IsDigit(character) {
			finish(true)
			last := &parts[len(parts)-1]
			last.text = cmp.Or(abbreviations[last.text], last.text)
		}
		text.WriteRune(character)
		previous = character
	}
	finish(false)
	return withoutEmptyEnds(parts)
}

// withoutEmptyEnds makes 1.0.0 equal to 1, also before a hyphen.
func withoutEmptyEnds(parts []mavenPart) []mavenPart {
	for i := len(parts) - 1; i >= 0; i-- {
		isEnd := i == len(parts)-1 || parts[i+1].isAfterHyphen
		if isEnd && parts[i].meansNothing() {
			parts = slices.Delete(parts, i, i+1)
		}
	}
	return parts
}

func (p mavenPart) meansNothing() bool {
	return strings.Trim(p.text, "0") == "" || p.rank() == rankOfRelease
}

func (p mavenPart) isNumber() bool { return p.text != "" && unicode.IsDigit(rune(p.text[0])) }

// abbreviations count only right before a number.
var abbreviations = map[string]string{"a": "alpha", "b": "beta", "m": "milestone"}

const rankOfRelease = 5

// rank orders the names that Maven knows. The others come after them, and numbers are last.
func (p mavenPart) rank() int {
	names := map[string]int{
		"alpha": 0, "beta": 1, "milestone": 2, "rc": 3, "cr": 3, "snapshot": 4,
		"": rankOfRelease, "final": rankOfRelease, "ga": rankOfRelease, "release": rankOfRelease, "sp": 6,
	}
	if rank, known := names[p.text]; known {
		return rank
	}
	const other, afterHyphen, afterDot = 7, 8, 9
	if !p.isNumber() {
		return other
	}
	if p.isAfterHyphen {
		return afterHyphen
	}
	return afterDot
}

func compareMaven(first, second mavenPart) int {
	if result := cmp.Compare(first.rank(), second.rank()); result != 0 {
		return result
	}
	left, leftErr := strconv.Atoi(first.text)
	right, rightErr := strconv.Atoi(second.text)
	if leftErr == nil && rightErr == nil {
		return cmp.Compare(left, right)
	}
	if first.rank() < rankOfRelease+2 {
		return 0
	}
	return cmp.Compare(first.text, second.text)
}
