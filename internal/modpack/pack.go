// Package modpack reads Modrinth modpacks (.mrpack) and turns them into instances.
package modpack

import (
	"archive/zip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/storage"
)

// Extension ends the name of every modpack.
const Extension = ".mrpack"

// Pack is a checked modpack.
type Pack struct {
	Name    string
	Version string
	Target  instance.Target
	// LoaderVersion is empty in a modpack without a mod loader.
	LoaderVersion string
	// Files has only what the game needs, and not what is for servers.
	Files []File
	// Ignored has the files and folders that belong to the launcher, and not to a modpack.
	Ignored []string
	// HasServerFiles tells that the archive also has files for servers.
	HasServerFiles bool
	// Changelog is empty when the modpack came from a file.
	Changelog string
	// path is empty when the provider has no archive, and then there are no overrides.
	path      string
	overrides []override
	source    source
	host      Host
}

// Loader is what the user has to install, such as "fabric 0.16.5".
func (p Pack) Loader() string {
	return strings.TrimSpace(string(p.Target.Loader) + " " + p.LoaderVersion)
}

type File struct {
	Path       string
	IsOptional bool
	sha512     string
	size       int64
	addresses  []string
}

const unknownSize = -1

// override is a file inside the archive, which replaces an earlier one at its path.
type override struct {
	entry string
	path  string
}

// source tells where a modpack came from, so it can be updated.
type source struct {
	provider string
	release  string
}

const localSource = "local"

// Later folders replace the files of earlier ones.
var overrideFolders = []string{"overrides/", "client-overrides/"}

const serverFolder = "server-overrides/"

// open checks everything in an archive before any of it is used.
func open(path string, host Host) (Pack, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Pack{}, storage.FileNotFoundError{Path: path}
	}
	if err != nil || !info.Mode().IsRegular() || filepath.Ext(path) != Extension {
		return Pack{}, InvalidArchiveError{Path: path}
	}
	archive, err := zip.OpenReader(path)
	if err != nil {
		return Pack{}, InvalidArchiveError{Path: path}
	}
	defer archive.Close()

	if err := CheckEntries(archive.File); err != nil {
		return Pack{}, err
	}
	content, err := archive.Open(indexFile)
	if err != nil {
		return Pack{}, InvalidIndexError{}
	}
	defer content.Close()
	parsed, err := parseIndex(content, host.Trusts)
	if err != nil {
		return Pack{}, err
	}
	pack := parsed.pack()
	pack.host = host
	pack.path = path
	pack.source = source{provider: localSource}
	if err := pack.addOverrides(archive.File); err != nil {
		return Pack{}, err
	}
	if err := pack.checkOverrides(archive); err != nil {
		return Pack{}, InvalidArchiveError{Path: path}
	}
	return pack, nil
}

// checkOverrides reads everything, because a zip reveals damage only when it is read.
func (p Pack) checkOverrides(archive *zip.ReadCloser) error {
	for _, override := range p.overrides {
		content, err := archive.Open(override.entry)
		if err != nil {
			return err
		}
		_, err = io.Copy(io.Discard, content)
		content.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// CheckEntries refuses names that are not safe on every system, or that repeat. It ignores letter case when it compares names, as many disks do.
func CheckEntries(entries []*zip.File) error {
	seen := map[string]bool{}
	for _, entry := range entries {
		name := strings.TrimSuffix(entry.Name, "/")
		if !isSafe(name) || seen[strings.ToLower(name)] {
			return UnsafePathError{Path: entry.Name}
		}
		seen[strings.ToLower(name)] = true
	}
	return nil
}

func (i index) pack() Pack {
	loader, loaderVersion, _ := i.loader()
	pack := Pack{
		LoaderVersion: loaderVersion,
		Name:          i.Name,
		Version:       i.Version,
		Target:        instance.Target{Version: instance.MinecraftVersion(i.Dependencies["minecraft"]), Loader: loader},
	}
	for _, indexed := range i.Files {
		if indexed.Environment.Client == unsupported {
			continue
		}
		size := int64(unknownSize)
		if indexed.Size != nil {
			size = *indexed.Size
		}
		pack.Files = append(pack.Files, File{
			Path:       indexed.Path,
			IsOptional: indexed.Environment.Client == optional,
			sha512:     strings.ToLower(indexed.Hashes.SHA512),
			size:       size,
			addresses:  indexed.Addresses,
		})
	}
	return pack
}

func (p *Pack) addOverrides(entries []*zip.File) error {
	indexed := map[string]bool{}
	for _, file := range p.Files {
		if indexed[strings.ToLower(file.Path)] {
			return CollisionError{Paths: []string{file.Path}}
		}
		indexed[strings.ToLower(file.Path)] = true
	}
	for _, folder := range overrideFolders {
		for _, entry := range entries {
			path, found := strings.CutPrefix(entry.Name, folder)
			if !found || entry.FileInfo().IsDir() {
				continue
			}
			if indexed[strings.ToLower(path)] {
				return CollisionError{Paths: []string{path}}
			}
			p.addOverride(override{entry: entry.Name, path: path})
		}
	}
	for _, entry := range entries {
		p.HasServerFiles = p.HasServerFiles || strings.HasPrefix(entry.Name, serverFolder)
	}
	return nil
}

func (p *Pack) addOverride(found override) {
	if !isManaged(found.path) {
		p.Ignored = appendMissing(p.Ignored, rootOf(found.path))
		return
	}
	p.overrides = append(p.overrides, found)
}

func (p Pack) OptionalFiles() int {
	count := 0
	for _, file := range p.Files {
		if file.IsOptional {
			count++
		}
	}
	return count
}

// paths returns every path that the modpack would create.
func (p Pack) paths() []string {
	var paths []string
	for _, file := range p.Files {
		paths = append(paths, file.Path)
	}
	for _, override := range p.overrides {
		paths = append(paths, override.path)
	}
	return paths
}

// Extras returns the files and folders outside the ones that every instance links. A
// folder is linked as a whole, so what a mod writes in it stays in the instance.
func (p Pack) Extras() []string {
	var extras []string
	for _, path := range p.paths() {
		if !isStandard(path) {
			extras = appendMissing(extras, rootOf(path))
		}
	}
	return extras
}

func appendMissing(texts []string, text string) []string {
	if slices.Contains(texts, text) {
		return texts
	}
	return append(texts, text)
}

func (p Pack) extractOverrides(directory string, isWanted func(path string) bool) error {
	if len(p.overrides) == 0 {
		return nil
	}
	archive, err := zip.OpenReader(p.path)
	if err != nil {
		return InvalidArchiveError{Path: p.path}
	}
	defer archive.Close()
	for _, override := range p.overrides {
		if !isWanted(override.path) {
			continue
		}
		if err := extract(archive, override, directory); err != nil {
			return err
		}
	}
	return nil
}

func extract(archive *zip.ReadCloser, override override, directory string) error {
	content, err := archive.Open(override.entry)
	if err != nil {
		return err
	}
	defer content.Close()
	path := filepath.Join(directory, filepath.FromSlash(override.path))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if _, err := io.Copy(file, content); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

// records returns the addons of the modpack. A file is identified by its project when
// its address tells it, and by its path otherwise. The dependencies stay unknown.
func (p Pack) records() []addon.Record {
	var records []addon.Record
	seen := map[addon.Key]bool{}
	for _, packed := range p.Files {
		file, err := addon.ParseFile(packed.Path)
		if err != nil || p.isOverridden(packed.Path) {
			continue
		}
		record := addon.Record{
			Key:           addon.LocalKey(file),
			Slug:          file.Name,
			Name:          file.Name,
			ReleaseID:     p.Version,
			ReleaseNumber: p.Version,
			File:          file,
			SHA512:        packed.sha512,
			Origin:        addon.FromModpack,
		}
		if origin, found := packed.origin(p.host); found && !seen[origin.Key] {
			record.Key, record.Slug, record.ReleaseID = origin.Key, origin.Project, origin.Release
		}
		seen[record.Key] = true
		records = append(records, record)
	}
	return records
}

func (p Pack) isOverridden(path string) bool {
	return slices.ContainsFunc(p.overrides, func(override override) bool { return strings.EqualFold(override.path, path) })
}

func (f File) origin(host Host) (Origin, bool) {
	for _, address := range f.addresses {
		if origin, found := host.Origin(address); found {
			return origin, true
		}
	}
	return Origin{}, false
}
