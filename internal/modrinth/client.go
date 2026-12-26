// Package modrinth reads the public API of Modrinth.
package modrinth

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"github.com/3nderXP/elo/internal/addon"
	"github.com/3nderXP/elo/internal/web"
)

const (
	Name    = "modrinth"
	Address = "https://api.modrinth.com/v2"

	largestAnswer    = 32 << 20
	releasesByAnswer = 100
	projectsByAnswer = 100
)

// Client implements addon.Provider.
type Client struct {
	address string
	web     web.Client
}

// NewClient identifies Elo to Modrinth, which requires it. Tests use another address.
func NewClient(version, address string) Client {
	return Client{
		address: address,
		web: web.Client{
			UserAgent: "3nderXP/elo/" + version + " (https://github.com/3nderXP/elo)",
			Patience:  web.Patience,
		},
	}
}

func (c Client) open(ctx context.Context, address string) (io.ReadCloser, error) {
	return ask(ctx, func() (*http.Response, error) { return c.web.Get(ctx, address) })
}

// ask waits and asks again when Modrinth wants fewer requests.
func ask(ctx context.Context, send func() (*http.Response, error)) (io.ReadCloser, error) {
	for range mostWaits {
		body, err := answerOf(send())
		limit, limited := errors.AsType[rateLimitError](err)
		if !limited {
			return body, err
		}
		if err := wait(ctx, limit.reset); err != nil {
			return nil, err
		}
	}
	return answerOf(send())
}

func answerOf(response *http.Response, err error) (io.ReadCloser, error) {
	if err != nil {
		return nil, err
	}
	if response.StatusCode == http.StatusTooManyRequests {
		return nil, errors.Join(rateLimitError{reset: resetOf(response.Header)}, response.Body.Close())
	}
	if response.StatusCode != http.StatusOK {
		return nil, errors.Join(web.StatusError{Code: response.StatusCode}, response.Body.Close())
	}
	return response.Body, nil
}

func (c Client) read(ctx context.Context, endpoint string, parameters url.Values, answer any) error {
	address := c.address + endpoint
	if len(parameters) > 0 {
		address += "?" + parameters.Encode()
	}
	body, err := c.open(ctx, address)
	if err != nil {
		return failure(err)
	}
	return decode(body, answer)
}

func decode(body io.ReadCloser, answer any) error {
	defer body.Close()
	if err := json.NewDecoder(io.LimitReader(body, largestAnswer)).Decode(answer); err != nil {
		return failure(err)
	}
	return nil
}

func failure(err error) error {
	return addon.ProviderError{Provider: "Modrinth", Cause: err}
}

func (c Client) Search(ctx context.Context, query addon.Query) (addon.Page, error) {
	var answer struct {
		Hits  []hit `json:"hits"`
		Total int   `json:"total_hits"`
	}
	err := c.read(ctx, "/search", url.Values{
		"query":  {query.Text},
		"facets": {facets(query)},
		"index":  {cmp.Or(indexes[query.Order], "relevance")},
		"limit":  {strconv.Itoa(query.Limit)},
		"offset": {strconv.Itoa(query.Offset)},
	}, &answer)
	page := addon.Page{Total: answer.Total}
	for _, hit := range answer.Hits {
		page.Results = append(page.Results, hit.result())
	}
	return page, err
}

var indexes = map[addon.SearchOrder]string{
	addon.ByDownloads: "downloads",
	addon.ByFollowers: "follows",
	addon.ByCreation:  "newest",
	addon.ByUpdate:    "updated",
}

// facets writes the filters of a search. Every inner list must match.
func facets(query addon.Query) string {
	filters := [][]string{}
	add := func(name, value string) {
		if value != "" {
			filters = append(filters, []string{name + ":" + value})
		}
	}
	add("project_type", string(query.Type))
	add("versions", query.Needs.MinecraftVersion)
	add("categories", query.Needs.Loader)
	return list(filters)
}

func list[T any](values []T) string {
	text, _ := json.Marshal(values)
	return string(text)
}

func (c Client) Project(ctx context.Context, idOrSlug string) (addon.Project, error) {
	var answer project
	err := c.read(ctx, "/project/"+url.PathEscape(idOrSlug), nil, &answer)
	if isNotFound(err) {
		return addon.Project{}, addon.ProjectNotFoundError{Text: idOrSlug}
	}
	return answer.project(), err
}

// Projects may return them in another order, and leaves out what does not exist.
func (c Client) Projects(ctx context.Context, ids []string) ([]addon.Project, error) {
	var projects []addon.Project
	for some := range slices.Chunk(ids, projectsByAnswer) {
		var answer []project
		if err := c.read(ctx, "/projects", url.Values{"ids": {list(some)}}, &answer); err != nil {
			return nil, err
		}
		for _, found := range answer {
			projects = append(projects, found.project())
		}
	}
	return projects, nil
}

func (c Client) CompatibleReleases(ctx context.Context, project addon.Project, needs addon.Needs) ([]addon.Release, error) {
	parameters := url.Values{}
	if needs.MinecraftVersion != "" {
		parameters.Set("game_versions", list([]string{needs.MinecraftVersion}))
	}
	if needs.Loader != "" {
		parameters.Set("loaders", list([]string{needs.Loader}))
	}
	// The changes of every release would be most of the answer.
	parameters.Set("include_changelog", "false")
	releases, err := c.readReleases(ctx, "/project/"+url.PathEscape(project.ID)+"/version", parameters)
	if isNotFound(err) {
		return nil, addon.ProjectNotFoundError{Text: project.ID}
	}
	return releases, err
}

func (c Client) Releases(ctx context.Context, ids []string) ([]addon.Release, error) {
	var releases []addon.Release
	for some := range slices.Chunk(ids, releasesByAnswer) {
		found, err := c.readReleases(ctx, "/versions", url.Values{"ids": {list(some)}})
		if err != nil {
			return nil, err
		}
		releases = append(releases, found...)
	}
	return releases, nil
}

func (c Client) readReleases(ctx context.Context, endpoint string, parameters url.Values) ([]addon.Release, error) {
	var answer []version
	if err := c.read(ctx, endpoint, parameters, &answer); err != nil {
		return nil, err
	}
	releases := make([]addon.Release, len(answer))
	for i, version := range answer {
		releases[i] = version.release()
	}
	return releases, nil
}

func (c Client) ReadPart(ctx context.Context, address string, offset, length int64) ([]byte, error) {
	if schemeOf(address) != schemeOf(c.address) {
		return nil, failure(web.InsecureAddressError{Address: address})
	}
	body, err := ask(ctx, func() (*http.Response, error) { return c.web.GetPart(ctx, address, offset, length) })
	if err != nil {
		return nil, failure(err)
	}
	defer body.Close()
	content, err := io.ReadAll(io.LimitReader(body, length))
	if err != nil {
		return nil, failure(err)
	}
	return content, nil
}

// Download refuses an address with less protection than the API itself.
func (c Client) Download(ctx context.Context, address string, destination io.Writer) error {
	if schemeOf(address) != schemeOf(c.address) {
		return failure(web.InsecureAddressError{Address: address})
	}
	body, err := c.open(ctx, address)
	if err != nil {
		return failure(err)
	}
	defer body.Close()
	connection, output := web.Copy(destination, body)
	if connection != nil {
		return failure(connection)
	}
	return output
}

func schemeOf(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return parsed.Scheme
}
