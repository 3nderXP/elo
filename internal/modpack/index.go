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
		SHA512 string `json:"sha512"`
	} `json:"hashes"`
	Addresses   []string `json:"downloads"`
	Size        *int64   `json:"fileSize"`
	Environment struct {
		Client string `json:"client"`
	} `json:"env"`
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
	// extraRoots are linked one file at a time, only in the instances that have them.
	extraRoots = []string{"data", "defaultconfigs", "kubejs", "scripts", "options.txt", "servers.dat", "icon.png"}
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
	_, err := i.loader()
	return i.Format == supportedForm && i.Game == "minecraft" && err == nil &&
		isPrintable(i.Name) && isPrintable(i.Version) && isPrintable(i.Dependencies["minecraft"])
}

func isPrintable(text string) bool {
	return text != "" && !strings.ContainsFunc(text, unicode.IsControl)
}

func (i index) loader() (instance.Loader, error) {
	found := instance.Vanilla
	for dependency := range i.Dependencies {
		loader, known := loaders[dependency]
		if !known {
			continue
		}
		if found != instance.Vanilla {
			return "", InvalidIndexError{}
		}
		found = loader
	}
	return found, nil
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

// isManaged tells whether the game can use a file. The list of extra paths of an
// instance separates them with commas.
func isManaged(path string) bool {
	return isStandard(path) || (slices.Contains(extraRoots, rootOf(path)) && !strings.ContainsAny(path, ",="))
}
