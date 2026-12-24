package addon

import (
	"context"
	"io"
	"maps"
	"slices"
)

// Provider is a public catalog of addons. The names it returns must be safe to print.
type Provider interface {
	Search(ctx context.Context, query Query) (Page, error)
	// Project fails with ProjectNotFoundError when there is none.
	Project(ctx context.Context, idOrSlug string) (Project, error)
	// CompatibleReleases returns the newest first.
	CompatibleReleases(ctx context.Context, project Project, needs Needs) ([]Release, error)
	// Releases may return them in another order, and leaves out what does not exist.
	Releases(ctx context.Context, ids []string) ([]Release, error)
	Download(ctx context.Context, address string, destination io.Writer) error
}

type Query struct {
	Text   string
	Type   Type
	Needs  Needs
	Limit  int
	Offset int
}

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
}

type Release struct {
	ID        string
	ProjectID string
	Number    string
	Loaders   []string
	File      RemoteFile
	// Dependencies has only the required ones.
	Dependencies []Dependency
}

type RemoteFile struct {
	Name    string
	Address string
	SHA512  string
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

func (p Providers) find(name string) (Provider, error) {
	provider, found := p[name]
	if !found {
		return nil, UnknownProviderError{Name: name}
	}
	return provider, nil
}
