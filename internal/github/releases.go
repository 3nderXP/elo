// Package github reads the published versions of Elo.
package github

import (
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/3nderXP/elo/internal/update"
	"github.com/3nderXP/elo/internal/web"
)

const (
	Address = "https://github.com"

	installScript = "install.sh"
	// tagPage comes before the tag in the address of a release.
	tagPage     = "/releases/tag/"
	largestFeed = 8 << 20
)

var errNoRelease = errors.New("there is no published release")

// Releases implements update.Releases. It uses only public pages, because the API limits
// how many times each address may ask.
type Releases struct {
	address string
	web     web.Client
}

// NewReleases uses another address in tests.
func NewReleases(version, address string) Releases {
	return Releases{address: address, web: web.Client{UserAgent: "elo/" + version, Patience: web.Patience}}
}

// Latest follows the redirect to the page of the newest stable release.
func (r Releases) Latest(ctx context.Context, repository string) (string, error) {
	response, err := r.web.Get(ctx, r.address+"/"+repository+"/releases/latest")
	if err != nil {
		return "", update.ReleasesError{Cause: err}
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", update.ReleasesError{Cause: web.StatusError{Code: response.StatusCode}}
	}
	_, tag, isRelease := strings.Cut(response.Request.URL.Path, tagPage)
	if !isRelease {
		return "", update.ReleasesError{Cause: errNoRelease}
	}
	return tag, nil
}

// feed is the page of the last releases for programs that follow news. It also has tags without a
// release, and nothing tells them apart.
type feed struct {
	Entries []struct {
		Link struct {
			Address string `xml:"href,attr"`
		} `xml:"link"`
	} `xml:"entry"`
}

func (f feed) tags() []string {
	var tags []string
	for _, entry := range f.Entries {
		_, escaped, _ := strings.Cut(entry.Link.Address, tagPage)
		if tag, err := url.PathUnescape(escaped); err == nil && tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}

func (r Releases) Recent(ctx context.Context, repository string) ([]string, error) {
	body, err := r.web.Open(ctx, r.address+"/"+repository+"/releases.atom")
	if err != nil {
		return nil, update.ReleasesError{Cause: err}
	}
	defer body.Close()
	var last feed
	if err := xml.NewDecoder(io.LimitReader(body, largestFeed)).Decode(&last); err != nil {
		return nil, update.ReleasesError{Cause: err}
	}
	return last.tags(), nil
}

func (r Releases) Download(ctx context.Context, repository string, version update.Version, file string, destination io.Writer) error {
	address := r.address + "/" + repository + "/releases/download/" + string(version) + "/" + file
	return r.fetch(ctx, address, update.FileMissingError{Version: version, File: file}, destination)
}

func (r Releases) Script(ctx context.Context, repository string, version update.Version, destination io.Writer) error {
	address := r.address + "/" + repository + "/raw/" + string(version) + "/" + installScript
	return r.fetch(ctx, address, update.FileMissingError{Version: version, File: installScript}, destination)
}

func (r Releases) fetch(ctx context.Context, address string, missing error, destination io.Writer) error {
	response, err := r.web.Get(ctx, address)
	if err != nil {
		return update.ReleasesError{Cause: err}
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return missing
	}
	if response.StatusCode != http.StatusOK {
		return update.ReleasesError{Cause: web.StatusError{Code: response.StatusCode}}
	}
	connection, output := web.Copy(destination, response.Body)
	if connection != nil {
		return update.ReleasesError{Cause: connection}
	}
	return output
}
