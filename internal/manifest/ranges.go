package manifest

import (
	"slices"
	"strconv"
	"strings"
)

// Answer tells whether a version is accepted.
type Answer string

const (
	Yes Answer = "yes"
	No  Answer = "no"
	// Unknown is for versions and ranges that do not follow the rules of the loader.
	Unknown Answer = "unknown"
)

// Range is a set of versions. The zero value has all of them.
type Range struct {
	// alternatives are lists of limits. One list is enough, but all of its limits count.
	alternatives [][]Limit
	compare      order
	isUnclear    bool
}

// Limit is one side of a range, such as ">=" and "1.2".
type Limit struct {
	Operator string
	Version  string
}

func (r Range) Accepts(version string) Answer {
	if r.isUnclear {
		return Unknown
	}
	if len(r.alternatives) == 0 {
		return Yes
	}
	answer := No
	for _, limits := range r.alternatives {
		switch r.acceptsAll(limits, version) {
		case Yes:
			return Yes
		case Unknown:
			answer = Unknown
		}
	}
	return answer
}

func (r Range) acceptsAll(limits []Limit, version string) Answer {
	answer := Yes
	for _, limit := range limits {
		result, isKnown := r.compare(version, limit.Version)
		if !isKnown && version == limit.Version {
			result, isKnown = 0, true
		}
		if !isKnown {
			answer = Unknown
			continue
		}
		if !limit.allows(result) {
			return No
		}
	}
	return answer
}

// IsBehind tells whether a version is newer than everything that the range accepts.
func (r Range) IsBehind(version string) bool {
	reaches := func(limits []Limit) bool { return !r.endsBefore(limits, version) }
	return len(r.alternatives) > 0 && !slices.ContainsFunc(r.alternatives, reaches)
}

func (r Range) endsBefore(limits []Limit, version string) bool {
	return slices.ContainsFunc(limits, func(limit Limit) bool {
		result, isKnown := r.compare(version, limit.Version)
		return isKnown && !strings.HasPrefix(limit.Operator, ">") && result >= 0 && !limit.allows(result)
	})
}

func (l Limit) allows(comparison int) bool {
	switch l.Operator {
	case ">=":
		return comparison >= 0
	case ">":
		return comparison > 0
	case "<=":
		return comparison <= 0
	case "<":
		return comparison < 0
	}
	return comparison == 0
}

// Limits returns the limits of a range without alternatives, which is easy to put in words.
// It leaves out the ones that another limit makes useless.
func (r Range) Limits() (limits []Limit, isSimple bool) {
	if len(r.alternatives) != 1 {
		return nil, false
	}
	all := r.alternatives[0]
	for i, limit := range all {
		isUseless := slices.ContainsFunc(all[:i], func(other Limit) bool { return r.isWithin(other, limit) }) ||
			slices.ContainsFunc(all[i+1:], func(other Limit) bool { return r.isWithin(other, limit) && !r.isWithin(limit, other) })
		if isUseless {
			continue
		}
		limit.Version = strings.TrimSuffix(limit.Version, "-")
		limits = append(limits, limit)
	}
	return limits, true
}

// isWithin tells whether everything that one limit accepts is accepted by the other.
func (r Range) isWithin(limit, other Limit) bool {
	if limit.Operator[0] != other.Operator[0] {
		return false
	}
	result, isKnown := r.compare(limit.Version, other.Version)
	if result == 0 {
		return isKnown && (limit.Operator == other.Operator || !strings.HasSuffix(limit.Operator, "="))
	}
	return isKnown && limit.Operator[0] != '=' && (result > 0) == (limit.Operator[0] == '>')
}

// IsAny tells that every version is accepted.
func (r Range) IsAny() bool { return !r.isUnclear && len(r.alternatives) == 0 }

func (r Range) String() string {
	if len(r.alternatives) == 0 {
		return "*"
	}
	alternatives := make([]string, len(r.alternatives))
	for i, limits := range r.alternatives {
		texts := make([]string, len(limits))
		for j, limit := range limits {
			texts[j] = strings.TrimPrefix(limit.Operator, "=") + strings.TrimSuffix(limit.Version, "-")
		}
		alternatives[i] = strings.Join(texts, " ")
	}
	return strings.Join(alternatives, ", ")
}

func (r Range) or(other Range) Range {
	if r.IsAny() || other.IsAny() {
		return Range{}
	}
	return Range{
		alternatives: slices.Concat(r.alternatives, other.alternatives),
		compare:      r.compare,
		isUnclear:    r.isUnclear || other.isUnclear,
	}
}

func (r Range) and(other Range) Range {
	if r.IsAny() {
		return other
	}
	if other.IsAny() {
		return r
	}
	// Real mods have a few. The combinations of many lists would fill the memory.
	const mostAlternatives = 1000
	if len(r.alternatives)*len(other.alternatives) > mostAlternatives {
		return Range{isUnclear: true}
	}
	both := Range{compare: r.compare, isUnclear: r.isUnclear || other.isUnclear}
	for _, left := range r.alternatives {
		for _, right := range other.alternatives {
			both.alternatives = append(both.alternatives, slices.Concat(left, right))
		}
	}
	return both
}

// withoutOperator is what a version alone means, which is not the same for every loader.
type withoutOperator func(version string) ([]Limit, bool)

func exactly(version string) ([]Limit, bool) { return []Limit{{"=", version}}, true }

func upToNextMajor(version string) ([]Limit, bool) { return upToNext(version, 1) }

// semanticRange reads the ranges of Fabric and Quilt, where any text is enough.
func semanticRange(texts []string, alone withoutOperator) Range {
	whole := Range{compare: semanticOrder}
	for _, text := range texts {
		var limits []Limit
		for word := range strings.FieldsSeq(text) {
			found, isClear := semanticLimits(word, alone)
			if !isClear {
				return Range{isUnclear: true}
			}
			limits = append(limits, found...)
		}
		if len(limits) == 0 {
			return Range{}
		}
		whole.alternatives = append(whole.alternatives, limits)
	}
	return whole
}

func semanticLimits(word string, alone withoutOperator) ([]Limit, bool) {
	if word == "*" {
		return nil, true
	}
	for _, operator := range []string{">=", "<=", ">", "<", "="} {
		if version, found := strings.CutPrefix(word, operator); found {
			return []Limit{{operator, version}}, true
		}
	}
	if version, found := strings.CutPrefix(word, "^"); found {
		return upToNext(version, 1)
	}
	if version, found := strings.CutPrefix(word, "~"); found {
		return upToNext(version, 2)
	}
	if version, found := cutWildcard(word); found {
		limits, isClear := upToNext(version, strings.Count(version, ".")+1)
		if isClear {
			limits[0].Version += "-"
		}
		return limits, isClear
	}
	return alone(word)
}

// cutWildcard drops the end of "1.2.x", and also of "1.x.x".
func cutWildcard(word string) (version string, found bool) {
	version = strings.TrimRight(word, ".xX*")
	return version, version != "" && version != word && word[len(version)] == '.'
}

// upToNext accepts what keeps the first numbers of a version. The limit ends in a hyphen,
// so it also excludes what comes before the next release.
func upToNext(version string, kept int) ([]Limit, bool) {
	parsed, isKnown := parseSemantic(version)
	if !isKnown {
		return nil, false
	}
	next := make([]string, kept)
	for i := range next {
		next[i] = strconv.Itoa(parsed.number(i))
	}
	next[kept-1] = strconv.Itoa(parsed.number(kept-1) + 1)
	return []Limit{{">=", version}, {"<", strings.Join(next, ".") + "-"}}, true
}

// mavenRange reads the ranges of Forge and NeoForge, such as "[1.0,2.0)". A version alone
// is only a recommendation.
func mavenRange(text string) Range {
	text = strings.TrimSpace(text)
	if !strings.ContainsAny(text, "[(") {
		return Range{}
	}
	whole := Range{compare: mavenOrder}
	for text != "" {
		end := strings.IndexAny(text, ")]")
		if end < 0 {
			return Range{isUnclear: true}
		}
		limits, isClear := mavenLimits(text[:end+1])
		if !isClear {
			return Range{isUnclear: true}
		}
		if len(limits) == 0 {
			return Range{}
		}
		whole.alternatives = append(whole.alternatives, limits)
		text = strings.TrimLeft(text[end+1:], ", ")
	}
	return whole
}

func mavenLimits(text string) (limits []Limit, isClear bool) {
	if len(text) < 2 || !strings.ContainsAny(text[:1], "[(") {
		return nil, false
	}
	lowest, highest, isPair := strings.Cut(text[1:len(text)-1], ",")
	lowest, highest = strings.TrimSpace(lowest), strings.TrimSpace(highest)
	if !isPair {
		return []Limit{{"=", lowest}}, lowest != ""
	}
	if lowest != "" {
		limits = append(limits, Limit{map[byte]string{'[': ">=", '(': ">"}[text[0]], lowest})
	}
	if highest != "" {
		limits = append(limits, Limit{map[byte]string{']': "<=", ')': "<"}[text[len(text)-1]], highest})
	}
	return limits, true
}
