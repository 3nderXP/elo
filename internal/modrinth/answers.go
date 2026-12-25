package modrinth

import (
	"cmp"
	"errors"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"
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
	// Categories has "library" for what only serves other projects.
	Categories []string `json:"categories"`
}

func (p project) project() addon.Project {
	return addon.Project{
		ID:          printable(p.ID),
		Slug:        printable(p.Slug),
		Name:        printable(p.Title),
		Type:        addon.Type(printable(p.Type)),
		IconAddress: p.Icon,
		IsLibrary:   slices.Contains(p.Categories, "library"),
	}
}

type version struct {
	ID           string       `json:"id"`
	ProjectID    string       `json:"project_id"`
	Number       string       `json:"version_number"`
	Channel      string       `json:"version_type"`
	PublishedAt  time.Time    `json:"date_published"`
	Changelog    string       `json:"changelog"`
	Loaders      []string     `json:"loaders"`
	Games        []string     `json:"game_versions"`
	Files        []file       `json:"files"`
	Dependencies []dependency `json:"dependencies"`
}

type file struct {
	Address   string `json:"url"`
	Name      string `json:"filename"`
	IsPrimary bool   `json:"primary"`
	Size      int64  `json:"size"`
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
	return addon.Release{
		ID:                printable(v.ID),
		ProjectID:         printable(v.ProjectID),
		Number:            printable(v.Number),
		Channel:           v.channel(),
		PublishedAt:       v.PublishedAt,
		Changelog:         printableLines(v.Changelog),
		Loaders:           v.Loaders,
		MinecraftVersions: v.Games,
		File:              addon.RemoteFile{Name: main.Name, Address: main.Address, SHA512: main.Hashes.SHA512, Size: main.Size},
		Dependencies:      v.relatedAs("required"),
		Optional:          v.relatedAs("optional"),
		Incompatible:      v.relatedAs("incompatible"),
		Embedded:          v.relatedAs("embedded"),
	}
}

// channel treats what it does not know as the least finished.
func (v version) channel() addon.Channel {
	channel, err := addon.ParseChannel(v.Channel)
	if err != nil {
		return addon.Alpha
	}
	return cmp.Or(channel, addon.Stable)
}

func (v version) relatedAs(kind string) []addon.Dependency {
	var related []addon.Dependency
	for _, other := range v.Dependencies {
		// Some have only the name of a file outside of Modrinth.
		if other.Kind == kind && other.ProjectID+other.VersionID != "" {
			related = append(related, addon.Dependency{ProjectID: other.ProjectID, ReleaseID: other.VersionID})
		}
	}
	return related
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

func printableLines(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		// Lists of changes use the spaces at the start.
		indentation := line[:len(line)-len(strings.TrimLeft(line, " "))]
		lines[i] = indentation + printable(line)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func isNotFound(err error) bool {
	status, ok := errors.AsType[web.StatusError](err)
	return ok && status.Code == http.StatusNotFound
}
