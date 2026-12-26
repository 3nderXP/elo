// Package manifest reads what a mod file says about itself: which mods it has, for which mod
// loaders, and what they need.
package manifest

import (
	"archive/zip"
	"bytes"
	"io"
	"maps"
	"slices"
	"strings"
)

// Mod loaders, with the names that instances and providers use.
const (
	Fabric   = "fabric"
	Quilt    = "quilt"
	Forge    = "forge"
	NeoForge = "neoforge"
)

const (
	// A file may carry others, which may carry more. Real mods stop at the second.
	deepestLevel       = 4
	largestDescription = 1 << 20
	largestCarried     = 64 << 20
)

// Kind is what a mod wants from another.
type Kind string

const (
	Required Kind = "required"
	// Optional is checked only when the other mod is present.
	Optional     Kind = "optional"
	Incompatible Kind = "incompatible"
)

// Relation is about another mod, or about the game and its loader.
type Relation struct {
	ID      string
	Kind    Kind
	Accepts Range
}

type Mod struct {
	ID      string
	Name    string
	Version string
	// Aliases are other mods that this one replaces.
	Aliases   []string
	Relations []Relation
}

// Manifest is what a file says to one mod loader.
type Manifest struct {
	Mods []Mod
	// Carried has the mods of the files inside this one.
	Carried []Mod
}

// Contents is everything that a file says about itself.
type Contents struct {
	// Name and Version are empty when the file does not tell them.
	Name    string
	Version string
	// spoken has a nil manifest for a description that could not be understood.
	spoken  map[string]*Manifest
	carried []Contents
}

// understood has the loaders whose descriptions each loader accepts, the best one first.
var understood = map[string][]string{
	Fabric:   {Fabric},
	Quilt:    {Quilt, Fabric},
	Forge:    {Forge},
	NeoForge: {NeoForge, Forge},
}

// Loaders returns the loaders that the file was made for.
func (c Contents) Loaders() []string {
	loaders := slices.Collect(maps.Keys(c.spoken))
	for _, inside := range c.carried {
		loaders = append(loaders, inside.Loaders()...)
	}
	slices.Sort(loaders)
	return slices.Compact(loaders)
}

// IsNamed tells whether a file or folder has the name of one of the mods, alone or before
// something else, such as "sodium-options.json".
func (c Contents) IsNamed(name string) bool {
	name = strings.ToLower(name)
	for _, description := range c.spoken {
		if description == nil {
			continue
		}
		for _, mod := range description.Mods {
			rest, found := strings.CutPrefix(name, strings.ToLower(mod.ID))
			if found && mod.ID != "" && (rest == "" || strings.ContainsAny(rest[:1], "-_.")) {
				return true
			}
		}
	}
	return false
}

// For returns what the file says to a loader. It is not known when the file says nothing
// to it, or when Elo does not understand it.
func (c Contents) For(loader string) (manifest Manifest, isKnown bool) {
	for _, language := range understood[loader] {
		description, speaks := c.spoken[language]
		if speaks && description == nil {
			return Manifest{}, false
		}
		if speaks {
			manifest.Mods, isKnown = description.Mods, true
			break
		}
	}
	for _, inside := range c.carried {
		carried, known := inside.For(loader)
		manifest.Carried = slices.Concat(manifest.Carried, carried.Mods, carried.Carried)
		isKnown = isKnown || known
	}
	return manifest, isKnown
}

// Read fails only when the file is damaged. One that is not a mod has empty contents.
func Read(file io.ReaderAt, size int64) (Contents, error) {
	return readLevel(file, size, 1)
}

// ReadAlone leaves out the files that this one carries, which take most of the time.
func ReadAlone(file io.ReaderAt, size int64) (Contents, error) {
	return readLevel(file, size, deepestLevel)
}

func readLevel(file io.ReaderAt, size int64, level int) (Contents, error) {
	archive, err := zip.NewReader(file, size)
	if err != nil {
		return Contents{}, err
	}
	entries := entriesOf(archive)
	contents := Contents{spoken: map[string]*Manifest{}}
	var carried []string
	for _, format := range formats {
		text, found, err := entries.read(format.path, largestDescription)
		if err != nil {
			return Contents{}, err
		}
		if !found {
			continue
		}
		described, err := format.parse(text, entries)
		contents.add(format.loader, described, err == nil)
		carried = append(carried, described.carried...)
	}
	if len(contents.spoken) == 0 {
		carried = append(carried, entries.attribute(embeddedMod))
	}
	contents.carried, err = entries.readCarried(carried, level)
	return contents, err
}

// add does not let a description of an old format replace a newer one.
func (c *Contents) add(loader string, described description, isUnderstood bool) {
	if loader == "" {
		return
	}
	if !isUnderstood {
		c.spoken[loader] = nil
		return
	}
	mods := make([]Mod, len(described.mods))
	for i, mod := range described.mods {
		mods[i] = mod.printable()
	}
	c.spoken[loader] = &Manifest{Mods: mods}
	if c.Name == "" && len(mods) > 0 {
		c.Name, c.Version = mods[0].Name, mods[0].Version
	}
}

// entries are the files of an archive by path.
type entries map[string]*zip.File

func entriesOf(archive *zip.Reader) entries {
	found := make(entries, len(archive.File))
	for _, file := range archive.File {
		found[file.Name] = file
	}
	return found
}

func (e entries) read(path string, largest int64) (content []byte, found bool, err error) {
	file, found := e[path]
	if !found {
		return nil, false, nil
	}
	opened, err := file.Open()
	if err != nil {
		return nil, true, err
	}
	defer opened.Close()
	content, err = io.ReadAll(io.LimitReader(opened, largest))
	return content, true, err
}

func (e entries) readCarried(paths []string, level int) ([]Contents, error) {
	if level == deepestLevel {
		return nil, nil
	}
	slices.Sort(paths)
	var carried []Contents
	for _, path := range slices.Compact(paths) {
		content, found, err := e.read(path, largestCarried)
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}
		// The loader also ignores a carried file that is not a mod.
		if inside, err := readLevel(bytes.NewReader(content), int64(len(content)), level+1); err == nil {
			carried = append(carried, inside)
		}
	}
	return carried, nil
}
