// Package modrinth reads the public API of Modrinth.
package modrinth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/3nderXP/elo/internal/addon"
)

const (
	Name    = "modrinth"
	Address = "https://api.modrinth.com/v2"

	patience         = 30 * time.Second
	largestAnswer    = 32 << 20
	releasesByAnswer = 100
	projectsByAnswer = 100
)

// Client implements addon.Provider.
type Client struct {
	address   string
	userAgent string
	http      *http.Client
	// patience is how long the provider may stay silent.
	patience time.Duration
}

// NewClient identifies Elo to Modrinth, which requires it. Tests use another address.
func NewClient(version, address string) Client {
	return Client{
		address:   address,
		userAgent: "3nderXP/elo/" + version + " (https://github.com/3nderXP/elo)",
		http:      &http.Client{CheckRedirect: refuseWeakerRedirect},
		patience:  patience,
	}
}

type statusError struct {
	code int
}

func (e statusError) Error() string {
	return fmt.Sprintf("HTTP %d %s", e.code, http.StatusText(e.code))
}

type insecureAddressError struct {
	address string
}

func (e insecureAddressError) Error() string { return "insecure address: " + e.address }

func refuseWeakerRedirect(request *http.Request, previous []*http.Request) error {
	if previous[0].URL.Scheme == "https" && request.URL.Scheme != "https" {
		return insecureAddressError{address: request.URL.String()}
	}
	if len(previous) >= 10 {
		return http.ErrUseLastResponse
	}
	return nil
}

// open waits and asks again when Modrinth wants fewer requests.
func (c Client) open(ctx context.Context, address string) (io.ReadCloser, error) {
	for range mostWaits {
		body, err := c.request(ctx, address)
		limit, limited := errors.AsType[rateLimitError](err)
		if !limited {
			return body, err
		}
		if err := wait(ctx, limit.reset); err != nil {
			return nil, err
		}
	}
	return c.request(ctx, address)
}

func (c Client) request(ctx context.Context, address string) (io.ReadCloser, error) {
	watched, watch := watchSilence(ctx, c.patience)
	request, err := http.NewRequestWithContext(watched, http.MethodGet, address, nil)
	if err != nil {
		return nil, errors.Join(err, watch.Close())
	}
	request.Header.Set("User-Agent", c.userAgent)
	response, err := c.http.Do(request)
	if err != nil {
		err = watch.explain(err)
		return nil, errors.Join(err, watch.Close())
	}
	watch.body = response.Body
	if response.StatusCode == http.StatusTooManyRequests {
		return nil, errors.Join(rateLimitError{reset: resetOf(response.Header)}, watch.Close())
	}
	if response.StatusCode != http.StatusOK {
		return nil, errors.Join(statusError{code: response.StatusCode}, watch.Close())
	}
	return watch, nil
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
		"limit":  {strconv.Itoa(query.Limit)},
		"offset": {strconv.Itoa(query.Offset)},
	}, &answer)
	page := addon.Page{Total: answer.Total}
	for _, hit := range answer.Hits {
		page.Results = append(page.Results, hit.result())
	}
	return page, err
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

// Download refuses an address with less protection than the API itself.
func (c Client) Download(ctx context.Context, address string, destination io.Writer) error {
	if schemeOf(address) != schemeOf(c.address) {
		return failure(insecureAddressError{address: address})
	}
	body, err := c.open(ctx, address)
	if err != nil {
		return failure(err)
	}
	defer body.Close()
	output := &recordingWriter{destination: destination}
	_, err = io.Copy(output, body)
	if err == nil || output.err != nil {
		return output.err
	}
	return failure(err)
}

func schemeOf(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return parsed.Scheme
}
