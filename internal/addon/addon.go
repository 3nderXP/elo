// Package addon searches, installs, and removes the mods, resource packs, and shaders
// of an instance.
package addon

import (
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

type Type string

const (
	Mod          Type = "mod"
	ResourcePack Type = "resourcepack"
	Shader       Type = "shader"
	Modpack      Type = "modpack"
)

func ParseType(text string) (Type, error) {
	kind := Type(text)
	if kind != Modpack && kind.folder() == "" {
		return "", InvalidTypeError{Text: text}
	}
	return kind, nil
}

// installable has the types that are a single file in a folder of the instance.
var installable = []Type{Mod, ResourcePack, Shader}

func (t Type) folder() string {
	return map[Type]string{Mod: "mods", ResourcePack: "resourcepacks", Shader: "shaderpacks"}[t]
}

// Platform is the mod that shows a shader. Elo cannot guess it from the instance.
type Platform string

const (
	Iris     Platform = "iris"
	Optifine Platform = "optifine"
)

// ParsePlatform accepts an empty text, because only shaders have a platform.
func ParsePlatform(text string) (Platform, error) {
	platform := Platform(text)
	if platform != "" && platform != Iris && platform != Optifine {
		return "", InvalidPlatformError{Text: text}
	}
	return platform, nil
}

// localSource is the provider of files that the user adopted.
const localSource = "local"

// Key identifies an addon in an instance: the provider and its project.
type Key string

func NewKey(provider, project string) Key {
	return Key(provider + ":" + project)
}

func (k Key) provider() string {
	provider, _, _ := strings.Cut(string(k), ":")
	return provider
}

// IsLocal tells that no provider has the addon, so it cannot be downloaded again.
func (k Key) IsLocal() bool { return k.provider() == localSource }

func (k Key) project() string {
	_, project, _ := strings.Cut(string(k), ":")
	return project
}

// File is an addon file directly inside its folder.
type File struct {
	Type Type
	Name string
}

func ParseFile(text string) (File, error) {
	folder, name := path.Split(filepath.ToSlash(text))
	at := slices.IndexFunc(installable, func(kind Type) bool { return kind.folder()+"/" == folder })
	if at < 0 || !isSafeName(name) {
		return File{}, InvalidPathError{Text: text}
	}
	return File{Type: installable[at], Name: name}, nil
}

func (f File) String() string {
	return path.Join(f.Type.folder(), f.Name)
}

func (f File) in(directory string) string {
	return filepath.Join(directory, f.Type.folder(), f.Name)
}

func (f File) isValid() bool {
	return f.Type.folder() != "" && isSafeName(f.Name)
}

// isSafeName rejects names that would leave the folder. They may come from a
// provider or from an edited registry.
func isSafeName(name string) bool {
	return filepath.IsLocal(name) && name != "." &&
		!strings.ContainsAny(name, `/\:`) && !strings.ContainsFunc(name, unicode.IsControl)
}
