package modpack

import (
	"archive/zip"
	"cmp"
	"context"
	"crypto/sha1"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"io"
	"slices"
	"strings"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/instance"
	"github.com/3nderXP/elo/internal/replica"
	"github.com/3nderXP/elo/internal/storage"
)

const (
	// FirstVersion is for who does not choose one.
	FirstVersion   = "1.0.0"
	overrideFolder = "overrides/"
)

// ownRecords only mean something to Elo.
var ownRecords = []string{"addons.conf", "icon.png"}

// Contents knows every file of an instance and the version of its mod loader.
type Contents interface {
	FilesOf(name instance.Name) ([]replica.File, error)
	LoaderVersion(name instance.Name) string
}

// Publisher finds the addresses of files by their SHA-512, and leaves out what it does
// not know.
type Publisher interface {
	Published(ctx context.Context, hashes []string) (addresses map[string]string, err error)
}

// Exporter turns instances into modpacks for other people.
type Exporter struct {
	home      storage.Home
	library   instance.Library
	contents  Contents
	publisher Publisher
	files     Files
}

func NewExporter(home storage.Home, library instance.Library, contents Contents, publisher Publisher, files Files) Exporter {
	return Exporter{home: home, library: library, contents: contents, publisher: publisher, files: files}
}

// Sharing says what to put in a modpack.
type Sharing struct {
	Instance instance.Name
	Path     string
	Version  string
	// LoaderVersion replaces the one that Elo knows.
	LoaderVersion    string
	IncludesWorlds   bool
	IncludesPersonal bool
}

// Export is a checked export that waits for the user's confirmation.
type Export struct {
	Sharing
	Target instance.Target
	// Linked has the addons that whoever imports the modpack downloads.
	Linked []string
	// Copied has the addons that go inside, because no address is known.
	Copied []string
	// Items is everything that goes inside.
	Items []replica.Item
	// LeftOut has the files and folders that stay out.
	LeftOut []string

	index     index
	overrides []replica.File
	exporter  Exporter
}

func (e Export) Size() int64 {
	var total int64
	for _, file := range e.overrides {
		total += file.Size
	}
	return total
}

func (e Exporter) PlanExport(ctx context.Context, sharing Sharing) (Export, error) {
	if err := storage.CheckNewFile(sharing.Path); err != nil {
		return Export{}, err
	}
	found, err := e.library.Find(sharing.Instance)
	if err != nil {
		return Export{}, err
	}
	sharing.Version = cmp.Or(sharing.Version, FirstVersion)
	sharing.LoaderVersion = cmp.Or(sharing.LoaderVersion, e.contents.LoaderVersion(sharing.Instance))
	planned := Export{Sharing: sharing, Target: found.Target(), exporter: e}
	dependencies, err := dependenciesOf(planned.Target, sharing.LoaderVersion)
	if err != nil {
		return Export{}, err
	}
	planned.index = index{
		Format: supportedForm, Game: "minecraft",
		Name: string(sharing.Instance), Version: sharing.Version,
		Dependencies: dependencies, Files: []indexedFile{},
	}
	if !planned.index.isValid() {
		return Export{}, InvalidIndexError{}
	}
	return planned, planned.choose(ctx)
}

func dependenciesOf(target instance.Target, loaderVersion string) (map[string]string, error) {
	if target.Version == "" || target.Version == instance.UnknownVersion {
		return nil, VersionUnknownError{}
	}
	dependencies := map[string]string{"minecraft": string(target.Version)}
	if target.Loader == "" || target.Loader == instance.Vanilla {
		return dependencies, nil
	}
	for dependency, loader := range loaders {
		if loader != target.Loader {
			continue
		}
		if loaderVersion == "" {
			return nil, LoaderVersionNeededError{Loader: loader}
		}
		dependencies[dependency] = loaderVersion
		return dependencies, nil
	}
	return nil, UnsupportedLoaderError{Loader: target.Loader}
}

// choose decides what goes as an address, what goes inside, and what stays out.
func (e *Export) choose(ctx context.Context) error {
	files, err := e.exporter.contents.FilesOf(e.Instance)
	if err != nil {
		return err
	}
	described, err := e.exporter.library.Describe(e.Instance)
	if err != nil {
		return err
	}
	var addons []replica.File
	seen := map[string]bool{}
	for _, file := range files {
		if slices.Contains(ownRecords, file.Path) {
			continue
		}
		folded := strings.ToLower(file.Path)
		if !Accepts(file.Path) || seen[folded] || !e.includes(file.Root(), described.ExtraPaths) {
			e.LeftOut = appendMissing(e.LeftOut, file.Root())
			continue
		}
		seen[folded] = true
		if isAddon(file.Path) {
			addons = append(addons, file)
			continue
		}
		e.overrides = append(e.overrides, file)
	}
	if err := e.link(ctx, addons); err != nil {
		return err
	}
	e.Items = replica.Summarize(e.overrides)
	return nil
}

// isAddon leaves out the settings that shaders keep beside them.
func isAddon(path string) bool {
	_, err := addon.ParseFile(path)
	name := strings.TrimSuffix(strings.ToLower(path), ".disabled")
	return err == nil && (strings.HasSuffix(name, ".jar") || strings.HasSuffix(name, ".zip"))
}

// includes trusts the modpack that the instance came from about its own folders.
func (e *Export) includes(root string, ofModpack []string) bool {
	if root == "saves" {
		return e.IncludesWorlds
	}
	isPersonal := instance.IsPersonal(root) && (instance.IsGameFile(root) || !slices.Contains(ofModpack, root))
	return e.IncludesPersonal || !isPersonal
}

func (e *Export) link(ctx context.Context, addons []replica.File) error {
	if len(addons) == 0 {
		return nil
	}
	indexed := make([]indexedFile, len(addons))
	hashes := make([]string, len(addons))
	for i, file := range addons {
		if err := ctx.Err(); err != nil {
			return err
		}
		described, err := indexFor(file)
		if err != nil {
			return err
		}
		indexed[i], hashes[i] = described, described.Hashes.SHA512
	}
	addresses, err := e.exporter.publisher.Published(ctx, hashes)
	if err != nil {
		return err
	}
	for i, file := range addons {
		address, isPublished := addresses[hashes[i]]
		if !isPublished {
			e.Copied = append(e.Copied, file.Path)
			e.overrides = append(e.overrides, file)
			continue
		}
		indexed[i].Addresses = []string{address}
		e.Linked = append(e.Linked, file.Path)
		e.index.Files = append(e.index.Files, indexed[i])
	}
	return nil
}

// indexFor calculates the two hashes that the format requires.
func indexFor(file replica.File) (indexedFile, error) {
	first, second := sha1.New(), sha512.New()
	if err := file.CopyTo(io.MultiWriter(first, second)); err != nil {
		return indexedFile{}, err
	}
	described := indexedFile{Path: file.Path, Size: &file.Size}
	described.Hashes.SHA1 = hex.EncodeToString(first.Sum(nil))
	described.Hashes.SHA512 = hex.EncodeToString(second.Sum(nil))
	return described, nil
}

// Apply writes exactly what the user saw. A file that changed since then stops it.
func (e Export) Apply(ctx context.Context, report func(addon.Progress)) error {
	unlock, err := e.exporter.files.Lock(e.exporter.home.LockFile())
	if err != nil {
		return err
	}
	defer unlock()
	return storage.WriteZip(e.Path, e.exporter.files.Move, func(archive *zip.Writer) error {
		return e.fill(ctx, archive, addon.EachPercent(report))
	})
}

func (e Export) fill(ctx context.Context, archive *zip.Writer, report func(addon.Progress)) error {
	content, err := archive.Create(indexFile)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(content)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(e.index); err != nil {
		return err
	}
	for i, file := range e.overrides {
		if err := ctx.Err(); err != nil {
			return err
		}
		report(addon.Progress{Name: file.Root(), Done: i, Total: len(e.overrides)})
		if _, err := file.AddTo(archive, overrideFolder+file.Path); err != nil {
			return err
		}
	}
	return nil
}
