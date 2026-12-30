package addon

import (
	"context"
	"io"
	"maps"
	"slices"
	"time"
)

// Provider is a public catalog of addons. The names it returns must be safe to print.
type Provider interface {
	About() About
	Search(ctx context.Context, query Query) (Page, error)
	// Project fails with ProjectNotFoundError when there is none.
	Project(ctx context.Context, idOrSlug string) (Project, error)
	// CompatibleReleases returns the newest first.
	CompatibleReleases(ctx context.Context, project Project, needs Needs) ([]Release, error)
	// Projects may return them in another order, and leaves out what does not exist.
	Projects(ctx context.Context, ids []string) ([]Project, error)
	// Releases may return them in another order, and leaves out what does not exist.
	Releases(ctx context.Context, ids []string) ([]Release, error)
	// Newest finds the newest release of what each file is a version of, by its SHA-512.
	Newest(ctx context.Context, hashes []string, needs Needs, channel Channel) (map[string]Release, error)
	// Identify finds the releases of files by their SHA-512. Only the hashes are sent.
	Identify(ctx context.Context, hashes []string) (map[string]Release, error)
	Download(ctx context.Context, address string, destination io.Writer) error
	// ReadPart returns a piece of a file, so that a mod can be checked before its download.
	ReadPart(ctx context.Context, address string, offset, length int64) ([]byte, error)
}

// About describes a provider without asking it.
type About struct {
	Title string
	Types []Type
}

func (a About) has(kind Type) bool { return slices.Contains(a.Types, kind) }

type Query struct {
	Text  string
	Type  Type
	Needs Needs
	// Only has the projects that may be found. Empty is all of them.
	Only   []string
	Order  SearchOrder
	Limit  int
	Offset int
}

// SearchOrder tells what comes first. Providers sort one way only: the most, or the latest.
type SearchOrder string

const (
	ByRelevance SearchOrder = ""
	ByDownloads SearchOrder = "downloads"
	ByFollowers SearchOrder = "followers"
	ByCreation  SearchOrder = "newest"
	ByUpdate    SearchOrder = "updated"
)

// Needs has what a release must support. An empty field accepts anything.
type Needs struct {
	MinecraftVersion string
	Loader           string
}

type Page struct {
	Results []Result
	Total   int
}

type Result struct {
	Project
	Key         Key
	Description string
	Downloads   int
}

type Project struct {
	ID   string
	Slug string
	Name string
	Type Type
	// IconAddress is empty when the project has no icon.
	IconAddress string
	// IsLibrary tells that it only serves other addons.
	IsLibrary bool
	// Pictures are empty for many projects.
	Pictures []Picture
}

// Picture is what an author shows on the page of a project.
type Picture struct {
	Address string
	// Preview is a smaller one, or the same when there is no other.
	Preview     string
	Title       string
	Description string
}

type Release struct {
	ID          string
	ProjectID   string
	Number      string
	Channel     Channel
	PublishedAt time.Time
	Changelog   string
	Loaders     []string
	// MinecraftVersions has the versions of the game that it supports.
	MinecraftVersions []string
	File              RemoteFile
	// Dependencies has only the required ones.
	Dependencies []Dependency
	Optional     []Dependency
	Incompatible []Dependency
	// Embedded are inside the file, so nobody has to install them.
	Embedded []Dependency
}

type RemoteFile struct {
	Name    string
	Address string
	SHA512  string
	Size    int64
}

// Dependency has a project, a release, or both.
type Dependency struct {
	ProjectID string
	ReleaseID string
}

// Providers has the available providers by name.
type Providers map[string]Provider

func (p Providers) Names() []string {
	return slices.Sorted(maps.Keys(p))
}

// NamesFor returns the providers with a type of addon.
func (p Providers) NamesFor(kind Type) []string {
	return slices.DeleteFunc(p.Names(), func(name string) bool { return !p[name].About().has(kind) })
}

func (p Providers) find(name string) (Provider, error) {
	provider, found := p[name]
	if !found {
		return nil, UnknownProviderError{Name: name}
	}
	return provider, nil
}
