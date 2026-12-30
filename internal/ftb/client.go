// Package ftb reads the public API of Feed The Beast, which only has modpacks.
package ftb

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/web"
)

const (
	Name  = "ftb"
	title = "Feed The Beast"
	// Address is open to other programs: https://www.feed-the-beast.com/blog/p/ftb-api
	Address = "https://api.feed-the-beast.com/v1/modpacks"

	// A modpack with eighteen thousand files is described in 14 MB.
	largestAnswer = 64 << 20
	// The catalog has about a hundred.
	mostPacks       = "500"
	questionsAtOnce = 6
)

// Client implements addon.Provider and modpack.Lister.
type Client struct {
	address string
	web     web.Client
	shelf   *shelf
}

// NewClient answers from another address in tests.
func NewClient(version, address string, now func() time.Time) Client {
	return Client{address: address, web: web.NewClient(version), shelf: newShelf(now)}
}

func (c Client) About() addon.About {
	return addon.About{Title: title, Types: []addon.Type{addon.Modpack}}
}

func (c Client) read(ctx context.Context, endpoint string, answer any) error {
	body, err := c.web.Open(ctx, c.address+"/public/modpack/"+endpoint)
	if err != nil {
		return failure(err)
	}
	if err := web.Decode(body, largestAnswer, answer); err != nil {
		return failure(err)
	}
	return nil
}

func failure(err error) error {
	return addon.ProviderError{Provider: title, Cause: err}
}

func (c Client) Search(ctx context.Context, query addon.Query) (addon.Page, error) {
	if query.Type != "" && query.Type != addon.Modpack {
		return addon.Page{}, nil
	}
	ids, err := c.matches(ctx, query)
	if err != nil {
		return addon.Page{}, err
	}
	if query.Needs == (addon.Needs{}) {
		packs, err := c.packs(ctx, pageOf(ids, query))
		return addon.Page{Results: resultsOf(packs), Total: len(ids)}, err
	}
	// The API only filters by name, so every candidate has to be read.
	packs, err := c.packs(ctx, ids)
	packs = slices.DeleteFunc(packs, func(candidate pack) bool { return len(candidate.releases(query.Needs)) == 0 })
	return addon.Page{Results: resultsOf(pageOf(packs, query)), Total: len(packs)}, err
}

func pageOf[T any](items []T, query addon.Query) []T {
	first := min(query.Offset, len(items))
	return items[first:min(first+query.Limit, len(items))]
}

func resultsOf(packs []pack) []addon.Result {
	var results []addon.Result
	for _, found := range packs {
		results = append(results, found.result())
	}
	return results
}

// lists has the endpoints that sort the catalog. The API counts who played, not who follows.
var lists = map[addon.SearchOrder]string{
	addon.ByFollowers: "popular/plays/" + mostPacks,
	addon.ByUpdate:    "updated/" + mostPacks,
	addon.ByCreation:  "all",
}

// matches returns the ids of what the user is looking for, in the chosen order.
func (c Client) matches(ctx context.Context, query addon.Query) ([]string, error) {
	sorted, err := c.ids(ctx, cmp.Or(lists[query.Order], "popular/installs/"+mostPacks))
	if err != nil {
		return nil, err
	}
	if query.Order == addon.ByCreation {
		slices.SortFunc(sorted, newestFirst)
	}
	if len(query.Only) > 0 {
		sorted = slices.DeleteFunc(sorted, func(id string) bool { return !slices.Contains(query.Only, id) })
	}
	text := strings.TrimSpace(query.Text)
	if text == "" {
		return sorted, nil
	}
	found, err := c.ids(ctx, "search/"+mostPacks+"?"+url.Values{"term": {text}}.Encode())
	return slices.DeleteFunc(sorted, func(id string) bool { return !slices.Contains(found, id) }), err
}

// newestFirst knows that the ids are numbers that grow.
func newestFirst(first, second string) int {
	return cmp.Or(cmp.Compare(len(second), len(first)), strings.Compare(second, first))
}

func (c Client) ids(ctx context.Context, endpoint string) ([]string, error) {
	var answer struct {
		Packs []json.Number `json:"packs"`
	}
	err := c.read(ctx, endpoint, &answer)
	ids := make([]string, len(answer.Packs))
	for i, id := range answer.Packs {
		ids[i] = id.String()
	}
	return ids, err
}

func (c Client) pack(ctx context.Context, idOrSlug string) (pack, error) {
	if remembered, found := c.shelf.find(idOrSlug); found {
		return remembered, nil
	}
	var answer pack
	err := c.read(ctx, url.PathEscape(idOrSlug), &answer)
	if web.IsNotFound(err) || (err == nil && !answer.isPublic()) {
		return pack{}, addon.ProjectNotFoundError{Text: idOrSlug}
	}
	if err != nil {
		return pack{}, err
	}
	c.shelf.keep(answer)
	return answer, nil
}

// packs leaves out what does not exist.
func (c Client) packs(ctx context.Context, ids []string) ([]pack, error) {
	found := make([]pack, len(ids))
	group, running := errgroup.WithContext(ctx)
	group.SetLimit(questionsAtOnce)
	for i, id := range ids {
		group.Go(func() error {
			var err error
			found[i], err = c.pack(running, id)
			if _, isMissing := errors.AsType[addon.ProjectNotFoundError](err); isMissing {
				return nil
			}
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	return slices.DeleteFunc(found, func(candidate pack) bool { return !candidate.isPublic() }), nil
}

func (c Client) Project(ctx context.Context, idOrSlug string) (addon.Project, error) {
	found, err := c.pack(ctx, idOrSlug)
	return found.project(), err
}

func (c Client) Projects(ctx context.Context, ids []string) ([]addon.Project, error) {
	packs, err := c.packs(ctx, ids)
	var projects []addon.Project
	for _, found := range packs {
		projects = append(projects, found.project())
	}
	return projects, err
}

func (c Client) CompatibleReleases(ctx context.Context, project addon.Project, needs addon.Needs) ([]addon.Release, error) {
	found, err := c.pack(ctx, project.ID)
	return found.releases(needs), err
}

// Releases also tells what each one changes.
func (c Client) Releases(ctx context.Context, ids []string) ([]addon.Release, error) {
	var releases []addon.Release
	for _, id := range ids {
		found, err := c.release(ctx, id)
		if _, isMissing := errors.AsType[addon.ProjectNotFoundError](err); isMissing {
			continue
		}
		if err != nil {
			return nil, err
		}
		releases = append(releases, found...)
	}
	return releases, nil
}

func (c Client) release(ctx context.Context, id string) ([]addon.Release, error) {
	parts := parseRelease(id)
	found, err := c.pack(ctx, parts.pack)
	if err != nil {
		return nil, err
	}
	releases := found.releases(addon.Needs{})
	at := slices.IndexFunc(releases, func(release addon.Release) bool { return release.ID == id })
	if at < 0 {
		return nil, nil
	}
	var changelog struct {
		Content string `json:"content"`
	}
	err = c.read(ctx, parts.endpoint()+"/changelog", &changelog)
	if web.IsNotFound(err) {
		err = nil
	}
	releases[at].Changelog = web.PrintableLines(changelog.Content)
	return releases[at : at+1], err
}

// Newest finds nothing, because only modpacks are here and nobody asks for them by hash.
func (c Client) Newest(context.Context, []string, addon.Needs, addon.Channel) (map[string]addon.Release, error) {
	return nil, nil
}

// Identify finds nothing, for the same reason.
func (c Client) Identify(context.Context, []string) (map[string]addon.Release, error) {
	return nil, nil
}

// ReadPart is only for mods.
func (c Client) ReadPart(context.Context, string, int64, int64) ([]byte, error) {
	return nil, failure(errors.ErrUnsupported)
}

// Download refuses an address with less protection than the API itself.
func (c Client) Download(ctx context.Context, address string, destination io.Writer) error {
	connection, output := c.web.Download(ctx, address, c.address, destination)
	if connection != nil {
		return failure(connection)
	}
	return output
}
