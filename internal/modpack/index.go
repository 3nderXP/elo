package modpack

import (
	"encoding/json"
	"io"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/3nderXP/elo/internal/instance"
)

const (
	indexFile     = "modrinth.index.json"
	largestIndex  = 32 << 20
	supportedForm = 1
)

// index is modrinth.index.json, as it is in the archive.
type index struct {
	Format       int               `json:"formatVersion"`
	Game         string            `json:"game"`
	Version      string            `json:"versionId"`
	Name         string            `json:"name"`
	Dependencies map[string]string `json:"dependencies"`
	Files        []indexedFile     `json:"files"`
}

type indexedFile struct {
	Path   string `json:"path"`
	Hashes struct {
		SHA1   string `json:"sha1,omitempty"`
		SHA512 string `json:"sha512"`
	} `json:"hashes"`
	Addresses   []string `json:"downloads"`
	Size        *int64   `json:"fileSize"`
	Environment struct {
		Client string `json:"client"`
	} `json:"env,omitzero"`
}

const (
	optional    = "optional"
	unsupported = "unsupported"
)

var (
	validHash    = regexp.MustCompile("^[0-9a-fA-F]{128}$")
	environments = []string{"", "required", optional, unsupported}

	loaders = map[string]instance.Loader{
		"fabric-loader": "fabric",
		"quilt-loader":  "quilt",
		"forge":         "forge",
		"neoforge":      "neoforge",
	}

	// standardFolders are linked in every instance.
	standardFolders = []string{"mods", "resourcepacks", "shaderpacks", "config", "saves"}
	// foreignRoots belong to launchers or to Elo, or have what the game writes for every
	// instance. Linking one of them could break the launcher.
	foreignRoots = []string{
		"assets", "bin", "libraries", "natives", "runtime", "versions",
		"crash-reports", "downloads", "logs", "screenshots", "server-resource-packs",
		"usercache.json", "usernamecache.json",
		"instance.conf", "addons.conf", "icon.png",
	}
	foreignPrefixes = []string{"launcher", ".elo"}
)

func parseIndex(content io.Reader, trusts func(address string) bool) (index, error) {
	var parsed index
	if err := json.NewDecoder(io.LimitReader(content, largestIndex)).Decode(&parsed); err != nil {
		return index{}, InvalidIndexError{}
	}
	if !parsed.isValid() {
		return index{}, InvalidIndexError{}
	}
	for _, file := range parsed.Files {
		if err := file.check(trusts); err != nil {
			return index{}, err
		}
	}
	return parsed, nil
}

func (i index) isValid() bool {
	_, _, err := i.loader()
	return i.Format == supportedForm && i.Game == "minecraft" && err == nil &&
		isPrintable(i.Name) && isPrintable(i.Version) && isPrintable(i.Dependencies["minecraft"])
}

func isPrintable(text string) bool {
	return text != "" && !strings.ContainsFunc(text, unicode.IsControl)
}

func (i index) loader() (loader instance.Loader, version string, err error) {
	loader = instance.Vanilla
	for dependency, needed := range i.Dependencies {
		known, isLoader := loaders[dependency]
		if !isLoader {
			continue
		}
		if loader != instance.Vanilla || strings.ContainsFunc(needed, unicode.IsControl) {
			return "", "", InvalidIndexError{}
		}
		loader, version = known, needed
	}
	return loader, version, nil
}

func (f indexedFile) check(trusts func(address string) bool) error {
	if !validHash.MatchString(f.Hashes.SHA512) || len(f.Addresses) == 0 ||
		!slices.Contains(environments, f.Environment.Client) || (f.Size != nil && *f.Size < 0) {
		return InvalidIndexError{}
	}
	if !isSafe(f.Path) {
		return UnsafePathError{Path: f.Path}
	}
	if !isManaged(f.Path) {
		return UnsupportedPathError{Path: f.Path}
	}
	for _, address := range f.Addresses {
		if !trusts(address) {
			return UntrustedAddressError{Address: address}
		}
	}
	return nil
}

// isSafe accepts only paths that stay inside the instance on every system.
func isSafe(path string) bool {
	return fs.ValidPath(path) && path != "." && filepath.IsLocal(filepath.FromSlash(path)) &&
		!strings.ContainsAny(path, `\:`) && !strings.ContainsFunc(path, unicode.IsControl)
}

func rootOf(path string) string {
	root, _, _ := strings.Cut(path, "/")
	return root
}

func isStandard(path string) bool {
	return slices.Contains(standardFolders, rootOf(path)) && strings.Contains(path, "/")
}

// isManaged tells whether an instance can have a file.
func isManaged(path string) bool {
	return isStandard(path) || isExtra(rootOf(path))
}

// Accepts tells whether a path is safe on every system and can be in an instance.
func Accepts(path string) bool { return isSafe(path) && isManaged(path) }

// IsExtra tells whether a path is outside the folders that every instance links.
func IsExtra(path string) bool { return isExtra(rootOf(path)) }

// isExtra ignores letter case, as many disks do. The list of extra paths of an instance
// separates them with commas.
func isExtra(root string) bool {
	folded := strings.ToLower(root)
	isForeign := slices.Contains(foreignRoots, folded) ||
		slices.ContainsFunc(foreignPrefixes, func(prefix string) bool { return strings.HasPrefix(folded, prefix) })
	return !isForeign && !slices.Contains(standardFolders, folded) && !strings.ContainsAny(root, ",=")
}
