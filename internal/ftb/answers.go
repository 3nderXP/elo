package ftb

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/web"
)

type pack struct {
	ID          json.Number `json:"id"`
	Slug        string      `json:"slug"`
	Name        string      `json:"name"`
	Synopsis    string      `json:"synopsis"`
	Description string      `json:"description"`
	Installs    int         `json:"installs"`
	IsPrivate   bool        `json:"private"`
	Pictures    []picture   `json:"art"`
	Versions    []version   `json:"versions"`
}

type picture struct {
	Address string `json:"url"`
	Kind    string `json:"type"`
}

type version struct {
	ID        json.Number `json:"id"`
	Name      string      `json:"name"`
	Channel   string      `json:"type"`
	Released  int64       `json:"released"`
	IsPrivate bool        `json:"private"`
	Targets   targets     `json:"targets"`
}

func (p pack) isPublic() bool { return p.ID != "" && !p.IsPrivate }

func (p pack) result() addon.Result {
	return addon.Result{
		Project:     p.project(),
		Description: web.Printable(cmp.Or(p.Synopsis, p.Description)),
		Downloads:   p.Installs,
	}
}

func (p pack) project() addon.Project {
	return addon.Project{
		ID:          p.ID.String(),
		Slug:        web.Printable(p.Slug),
		Name:        web.Printable(p.Name),
		Type:        addon.Modpack,
		IconAddress: p.icon(),
		Pictures:    p.screenshots(),
	}
}

func (p pack) icon() string {
	at := slices.IndexFunc(p.Pictures, func(candidate picture) bool { return candidate.Kind == "square" })
	if at < 0 {
		return ""
	}
	return p.Pictures[at].Address
}

// screenshots leaves out what is only for the page, such as a logo.
func (p pack) screenshots() []addon.Picture {
	var found []addon.Picture
	for _, one := range p.Pictures {
		if one.Kind == "screenshot" {
			found = append(found, addon.Picture{Address: one.Address, Preview: one.Address})
		}
	}
	return found
}

// releases returns the newest first.
func (p pack) releases(needs addon.Needs) []addon.Release {
	var found []addon.Release
	for _, candidate := range p.Versions {
		if !candidate.IsPrivate && candidate.Targets.support(needs) {
			found = append(found, candidate.release(p.ID.String()))
		}
	}
	slices.SortStableFunc(found, func(first, second addon.Release) int {
		return cmp.Or(second.PublishedAt.Compare(first.PublishedAt), newestFirst(first.ID, second.ID))
	})
	return found
}

func (v version) release(pack string) addon.Release {
	game, loader := v.Targets.game(), v.Targets.loader()
	return addon.Release{
		ID:                releaseID{pack: pack, version: v.ID.String()}.String(),
		ProjectID:         pack,
		Number:            web.Printable(v.Name),
		Channel:           v.channel(),
		PublishedAt:       time.Unix(v.Released, 0).UTC(),
		Loaders:           []string{loader.Name},
		MinecraftVersions: []string{game.Version},
	}
}

// channel treats what it does not know, such as "archived", as the least finished.
func (v version) channel() addon.Channel {
	channel, err := addon.ParseChannel(v.Channel)
	if err != nil {
		return addon.Alpha
	}
	return cmp.Or(channel, addon.Stable)
}

// target is something that a modpack runs on.
type target struct {
	Kind    string `json:"type"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

type targets []target

func (t targets) game() target { return t.first("game") }

func (t targets) loader() target { return t.first("modloader") }

func (t targets) first(kind string) target {
	at := slices.IndexFunc(t, func(candidate target) bool { return candidate.Kind == kind })
	if at < 0 {
		return target{}
	}
	return t[at]
}

func (t targets) support(needs addon.Needs) bool {
	return (needs.MinecraftVersion == "" || needs.MinecraftVersion == t.game().Version) &&
		(needs.Loader == "" || needs.Loader == t.loader().Name)
}

// releaseID also has the modpack, because the API does not find a version without it.
type releaseID struct{ pack, version string }

func parseRelease(text string) releaseID {
	pack, version, _ := strings.Cut(text, "-")
	return releaseID{pack: pack, version: version}
}

func (r releaseID) String() string { return r.pack + "-" + r.version }

func (r releaseID) endpoint() string { return r.pack + "/" + r.version }
