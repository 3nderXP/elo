package modrinth

import (
	"errors"
	"net/http"
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/modpack"
	"github.com/3nderXP/elo/internal/web"
)

type hit struct {
	ID          string `json:"project_id"`
	Slug        string `json:"slug"`
	Type        string `json:"project_type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Downloads   int    `json:"downloads"`
	Icon        string `json:"icon_url"`
}

func (h hit) result() addon.Result {
	found := project{ID: h.ID, Slug: h.Slug, Type: h.Type, Title: h.Title, Icon: h.Icon}
	return addon.Result{Project: found.project(), Description: printable(h.Description), Downloads: h.Downloads}
}

type project struct {
	ID    string `json:"id"`
	Slug  string `json:"slug"`
	Type  string `json:"project_type"`
	Title string `json:"title"`
	Icon  string `json:"icon_url"`
}

func (p project) project() addon.Project {
	return addon.Project{
		ID:          printable(p.ID),
		Slug:        printable(p.Slug),
		Name:        printable(p.Title),
		Type:        addon.Type(printable(p.Type)),
		IconAddress: p.Icon,
	}
}

type version struct {
	ID           string       `json:"id"`
	ProjectID    string       `json:"project_id"`
	Number       string       `json:"version_number"`
	Loaders      []string     `json:"loaders"`
	Files        []file       `json:"files"`
	Dependencies []dependency `json:"dependencies"`
}

type file struct {
	Address   string `json:"url"`
	Name      string `json:"filename"`
	IsPrimary bool   `json:"primary"`
	Hashes    struct {
		SHA512 string `json:"sha512"`
	} `json:"hashes"`
}

type dependency struct {
	ProjectID string `json:"project_id"`
	VersionID string `json:"version_id"`
	Kind      string `json:"dependency_type"`
}

func (v version) release() addon.Release {
	main := v.mainFile()
	release := addon.Release{
		ID:        printable(v.ID),
		ProjectID: printable(v.ProjectID),
		Number:    printable(v.Number),
		Loaders:   v.Loaders,
		File:      addon.RemoteFile{Name: main.Name, Address: main.Address, SHA512: main.Hashes.SHA512},
	}
	for _, needed := range v.Dependencies {
		// Some have only the name of a file outside of Modrinth.
		if needed.Kind == "required" && needed.ProjectID+needed.VersionID != "" {
			release.Dependencies = append(release.Dependencies, addon.Dependency{
				ProjectID: needed.ProjectID,
				ReleaseID: needed.VersionID,
			})
		}
	}
	return release
}

// mainFile returns the file marked as primary, or the first one when none is. A release
// of a modpack may have other files beside the modpack itself.
func (v version) mainFile() file {
	candidates := v.Files
	isModpack := func(candidate file) bool { return path.Ext(candidate.Name) == modpack.Extension }
	if slices.ContainsFunc(v.Files, isModpack) {
		candidates = slices.DeleteFunc(slices.Clone(v.Files), func(other file) bool { return !isModpack(other) })
	}
	if at := slices.IndexFunc(candidates, func(candidate file) bool { return candidate.IsPrimary }); at >= 0 {
		return candidates[at]
	}
	if len(candidates) == 0 {
		return file{}
	}
	return candidates[0]
}

// printable drops what could control the terminal or break a line of a .conf file.
// Anyone can choose the name of a project.
func printable(text string) string {
	return strings.TrimSpace(strings.Map(func(character rune) rune {
		if unicode.IsControl(character) || unicode.Is(unicode.Cf, character) {
			return -1
		}
		return character
	}, text))
}

func isNotFound(err error) bool {
	status, ok := errors.AsType[web.StatusError](err)
	return ok && status.Code == http.StatusNotFound
}
