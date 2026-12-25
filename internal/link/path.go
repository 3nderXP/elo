package link

import (
	"regexp"
	"slices"
	"strings"
)

const backupSuffix = ".bak"

// Path is a managed file or directory, relative to .minecraft, with slashes on
// every system.
type Path string

var driveLetter = regexp.MustCompile("^[a-zA-Z]:")

// ParsePath accepts only paths that stay inside the directory they are joined to.
func ParsePath(text string) (Path, error) {
	if strings.ContainsAny(text, "\n\r\t\\=,") || driveLetter.MatchString(text) {
		return "", InvalidPathError{Text: text}
	}
	for part := range strings.SplitSeq(text, "/") {
		if part == "" || part == "." || part == ".." {
			return "", InvalidPathError{Text: text}
		}
	}
	return Path(text), nil
}

func parsePaths(texts []string) ([]Path, error) {
	var paths []Path
	for _, text := range texts {
		path, err := ParsePath(text)
		if err != nil {
			return nil, err
		}
		paths = append(paths, path)
	}
	return paths, nil
}

func (p Path) isNested() bool { return strings.Contains(string(p), "/") }

func (p Path) isInside(directory Path) bool {
	return strings.HasPrefix(string(p), string(directory)+"/")
}

func (p Path) overlaps(other Path) bool {
	return p == other || p.isInside(other) || other.isInside(p)
}

// conflictsWith finds paths that look separate but share a place: on disks that
// ignore letter case, or in the directory of backups.
func (p Path) conflictsWith(other Path) bool {
	folded, otherFolded := p.fold(), other.fold()
	if folded.overlaps(otherFolded) {
		return !p.overlaps(other)
	}
	return folded.isInside(otherFolded+backupSuffix) || otherFolded.isInside(folded+backupSuffix)
}

func (p Path) fold() Path {
	return Path(strings.ToLower(string(p)))
}

// selectPaths adds the wanted paths to the ones already in use, which are always
// kept: they have links or backups to be released. A wanted path inside another
// is left out, because linking the outer one is enough. The result starts with
// the paths inside others, which must be released first.
func selectPaths(inUse, wanted []Path) (selected, conflicting []Path) {
	all := slices.Concat(inUse, wanted)
	for _, path := range inUse {
		if !slices.Contains(selected, path) {
			selected = append(selected, path)
		}
	}
	for _, path := range wanted {
		if slices.Contains(selected, path) || slices.ContainsFunc(all, path.isInside) {
			continue
		}
		if slices.ContainsFunc(selected, path.conflictsWith) {
			conflicting = append(conflicting, path)
			continue
		}
		selected = append(selected, path)
	}
	return innerFirst(selected), conflicting
}

func innerFirst(paths []Path) []Path {
	var inner, outer []Path
	for _, path := range paths {
		if slices.ContainsFunc(paths, path.isInside) {
			inner = append(inner, path)
			continue
		}
		outer = append(outer, path)
	}
	return append(inner, outer...)
}
