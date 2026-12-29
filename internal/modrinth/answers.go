package modrinth

import (
	"cmp"
	"path"
	"slices"
	"time"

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
	// Featured is not in the gallery. Both have only small pictures, without titles.
	Featured string   `json:"featured_gallery"`
	Gallery  []string `json:"gallery"`
}

func (h hit) result() addon.Result {
	found := project{ID: h.ID, Slug: h.Slug, Type: h.Type, Title: h.Title, Icon: h.Icon}
	for _, address := range append([]string{h.Featured}, h.Gallery...) {
		if address != "" {
			found.Gallery = append(found.Gallery, picture{Preview: address})
		}
	}
	return addon.Result{Project: found.project(), Description: web.Printable(h.Description), Downloads: h.Downloads}
}

type project struct {
	ID    string `json:"id"`
	Slug  string `json:"slug"`
	Type  string `json:"project_type"`
	Title string `json:"title"`
	Icon  string `json:"icon_url"`
	// Categories has "library" for what only serves other projects.
	Categories []string  `json:"categories"`
	Gallery    []picture `json:"gallery"`
}

type picture struct {
	Address     string `json:"raw_url"`
	Preview     string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	IsFeatured  bool   `json:"featured"`
	Ordering    int    `json:"ordering"`
}

// pictures starts with the one that the author prefers, as the website does.
func (p project) pictures() []addon.Picture {
	sorted := slices.SortedStableFunc(slices.Values(p.Gallery), func(first, second picture) int {
		if first.IsFeatured != second.IsFeatured {
			return map[bool]int{true: -1, false: 1}[first.IsFeatured]
		}
		return cmp.Compare(first.Ordering, second.Ordering)
	})
	var pictures []addon.Picture
	for _, one := range sorted {
		pictures = append(pictures, addon.Picture{
			Address: cmp.Or(one.Address, one.Preview), Preview: one.Preview,
			Title: web.Printable(one.Title), Description: web.Printable(one.Description),
		})
	}
	return pictures
}

func (p project) project() addon.Project {
	return addon.Project{
		ID:          web.Printable(p.ID),
		Slug:        web.Printable(p.Slug),
		Name:        web.Printable(p.Title),
		Type:        addon.Type(web.Printable(p.Type)),
		IconAddress: p.Icon,
		IsLibrary:   slices.Contains(p.Categories, "library"),
		Pictures:    p.pictures(),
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
		ID:                web.Printable(v.ID),
		ProjectID:         web.Printable(v.ProjectID),
		Number:            web.Printable(v.Number),
		Channel:           v.channel(),
		PublishedAt:       v.PublishedAt,
		Changelog:         web.PrintableLines(v.Changelog),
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
