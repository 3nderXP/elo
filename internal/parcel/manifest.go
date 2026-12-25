package parcel

import (
	"encoding/json"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/modpack"
)

const (
	manifestFile    = "elo-instance.json"
	contentFolder   = "files/"
	currentFormat   = 1
	largestManifest = 64 << 20
)

// ownRecords are files of Elo that go along with the instance.
var ownRecords = []string{"addons.conf", "icon.png"}

var validHash = regexp.MustCompile("^[0-9a-f]{128}$")

// manifest describes a parcel. Newer versions of Elo may add fields without a new format.
type manifest struct {
	Format        int           `json:"format"`
	Name          string        `json:"name"`
	Minecraft     string        `json:"minecraft"`
	Loader        string        `json:"loader"`
	LoaderVersion string        `json:"loaderVersion,omitempty"`
	Modpack       packedModpack `json:"modpack,omitzero"`
	ExtraPaths    []string      `json:"extraPaths,omitempty"`
	Files         []packedFile  `json:"files"`
}

type packedModpack struct {
	Name          string `json:"name"`
	Version       string `json:"version"`
	Source        string `json:"source"`
	SourceVersion string `json:"sourceVersion"`
}

type packedFile struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA512 string `json:"sha512"`
}

func newManifest(name instance.Name, described instance.Imported) manifest {
	return manifest{
		Format:        currentFormat,
		Name:          string(name),
		Minecraft:     string(described.Target.Version),
		Loader:        string(described.Target.Loader),
		LoaderVersion: described.LoaderVersion,
		Modpack: packedModpack{
			Name: described.Modpack, Version: described.Version,
			Source: described.Source, SourceVersion: described.SourceVersion,
		},
		ExtraPaths: described.ExtraPaths,
	}
}

func readManifest(content io.Reader) (manifest, error) {
	var read manifest
	if err := json.NewDecoder(io.LimitReader(content, largestManifest)).Decode(&read); err != nil {
		return manifest{}, err
	}
	if read.Format > currentFormat {
		return manifest{}, NewerFormatError{}
	}
	return read, read.check()
}

// check trusts nothing, because anybody can make a parcel.
func (m manifest) check() error {
	texts := []string{m.Name, m.Minecraft, m.Loader, m.LoaderVersion, m.Modpack.Name, m.Modpack.Version, m.Modpack.Source, m.Modpack.SourceVersion}
	hasControl := func(text string) bool { return strings.ContainsFunc(text, unicode.IsControl) }
	if m.Format < 1 || slices.ContainsFunc(texts, hasControl) {
		return errInvalid
	}
	for _, path := range m.ExtraPaths {
		if !modpack.Accepts(path) || strings.Contains(path, ",") {
			return modpack.UnsafePathError{Path: path}
		}
	}
	for _, file := range m.Files {
		if !accepts(file.Path) {
			return modpack.UnsafePathError{Path: file.Path}
		}
		if file.Size < 0 || !validHash.MatchString(file.SHA512) {
			return errInvalid
		}
	}
	return nil
}

func accepts(path string) bool {
	return slices.Contains(ownRecords, path) || modpack.Accepts(path)
}

func (m manifest) describe() instance.Imported {
	return instance.Imported{
		Target:        instance.Target{Version: instance.MinecraftVersion(m.Minecraft), Loader: instance.Loader(m.Loader)},
		LoaderVersion: m.LoaderVersion,
		Modpack:       m.Modpack.Name,
		Version:       m.Modpack.Version,
		Source:        m.Modpack.Source,
		SourceVersion: m.Modpack.SourceVersion,
		ExtraPaths:    m.extraPaths(),
	}
}

// extraPaths also has what only the settings of the other computer kept separate.
func (m manifest) extraPaths() []string {
	paths := slices.Clone(m.ExtraPaths)
	for _, file := range m.Files {
		root, _, _ := strings.Cut(file.Path, "/")
		isKnown := instance.Ownerships{}.Of(root) == instance.Own
		if !slices.Contains(ownRecords, root) && modpack.IsExtra(root) && !isKnown {
			paths = append(paths, root)
		}
	}
	slices.Sort(paths)
	return slices.Compact(paths)
}
